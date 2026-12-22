package highlighter

import (
	"bytes"
	"errors"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/lasseh/jink/lexer"
)

// streamFixtures are byte sequences a PTY session really produces.
var streamFixtures = map[string]string{
	"config":          "set interfaces ge-0/0/0 unit 0\nset system host-name r1\n",
	"show table":      "Peer  AS  InPkt  State\n10.0.0.1  65001  12  Establ\n",
	"keystroke echo":  "user@r> s\x08 \x08show route\r\n",
	"prompt redraw":   "user@r> show\r\x1b[Kuser@r> show route",
	"erase and retry": "set\b \b\b \b\b \bdelete system\r\n",
	"erase to end":    "foo\x1b[K+ bar\r\n",
	"window title":    "\x1b]0;user@r: ~\x07user@r> ",
	"title with ST":   "\x1b]0;title\x1b\\set system\n",
	"colored input":   "\x1b[1m\x1b[32muser@r>\x1b[0m show\r\n",
	"cursor moves":    "abc \x1b[10D set \x1b[2Cxyz\n",
	"stray escape":    "abc \x1b",
	"private mode":    "\x1b[?25lset system\x1b[?25h\r\n",
	"reverse video":   "\x1b[7mset system\x1b[27m up\r\n",
	"full-screen":     "\x1b[?1049h\x1b[2Jset system\x1b[?1049l$ set up\r\n",
	"no newline":      "user@r> ",
}

// chunk splits data into pieces of the given size.
func chunk(data string, size int) []string {
	var pieces []string
	for len(data) > size {
		pieces = append(pieces, data[:size])
		data = data[size:]
	}
	return append(pieces, data)
}

// runStream writes pieces to a new Stream one at a time and returns the output.
func runStream(t *testing.T, pieces []string) string {
	t.Helper()
	var out bytes.Buffer
	writeAll(t, New().NewStream(&out), pieces)
	return out.String()
}

// writeAll writes pieces to s one at a time and flushes it.
func writeAll(t *testing.T, s *Stream, pieces []string) {
	t.Helper()
	for _, piece := range pieces {
		if _, err := s.Write([]byte(piece)); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
}

// marker stands in for every color in assertPreserved, so a color added by the
// Stream can't be confused with one in the input.
const marker = "\x01"

var markedToken = regexp.MustCompile(marker + "([^" + marker + "\x1b]*)\x1b\\[0m")

// assertPreserved streams pieces and checks that the output is input with colors
// around some of its text, and nothing else.
func assertPreserved(t *testing.T, input string, pieces []string) {
	t.Helper()
	theme := DefaultTheme()
	for tokenType := lexer.TokenText; tokenType <= lexer.TokenDiffContext; tokenType++ {
		if theme.GetColor(tokenType) != "" {
			theme.SetColor(tokenType, marker)
		}
	}
	var out bytes.Buffer
	s := NewWithTheme(theme).NewStream(&out)
	writeAll(t, s, pieces)

	if got := markedToken.ReplaceAllString(out.String(), "$1"); got != input {
		t.Fatalf("input not preserved:\n  input:  %q\n  output: %q", input, out.String())
	}
}

func TestStreamPreservesBytesAcrossChunkings(t *testing.T) {
	for name, input := range streamFixtures {
		t.Run(name, func(t *testing.T) {
			for size := 1; size <= len(input); size++ {
				assertPreserved(t, input, chunk(input, size))
			}
		})
	}
}

func TestStreamSplitsAtLinesMatchSingleWrite(t *testing.T) {
	input := "Peer  AS  InPkt  State\n10.0.0.1  65001  12  Establ\nuser@r> show route\nset system\n"
	want := runStream(t, []string{input})
	got := runStream(t, strings.SplitAfter(input, "\n"))
	if got != want {
		t.Errorf("line chunks differ from a single write:\n  got:  %q\n  want: %q", got, want)
	}
}

func TestStreamLexesInLineContext(t *testing.T) {
	theme := DefaultTheme()
	tests := []struct {
		name   string
		pieces []string
		want   string
		token  lexer.TokenType
	}{
		{"word finished in a later write", []string{"user@r> sho", "w route"}, "w", lexer.TokenCommand},
		{"fragment is not the first word", []string{"set foo ", "bar"}, "bar", lexer.TokenValue},
		{"prompt split across writes", []string{"user@", "r> "}, "r", lexer.TokenPromptHostOper},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := runStream(t, tt.pieces)
			want := theme.GetColor(tt.token) + tt.want + Reset
			if !strings.HasSuffix(strings.TrimRight(got, " "), want) && !strings.Contains(got, want) {
				t.Errorf("want %q in %q", want, got)
			}
		})
	}
}

func TestStreamEscapeDoesNotStartALine(t *testing.T) {
	got := runStream(t, []string{"foo\x1b[K+ bar\n"})
	diff := DefaultTheme().GetColor(lexer.TokenDiffAdd) + "+"
	if strings.Contains(got, diff) {
		t.Errorf("mid-line + colored as a diff line: %q", got)
	}
}

func TestStreamCarriageReturnStartsALine(t *testing.T) {
	// The space matters: "abc" alone would still read as part of a prompt.
	got := runStream(t, []string{"old text", "\ruser@r> "})
	want := DefaultTheme().GetColor(lexer.TokenPromptUser) + "user" + Reset
	if !strings.Contains(got, want) {
		t.Errorf("prompt after \\r not recognized: %q", got)
	}
}

func TestStreamBackspaceEditsLineContext(t *testing.T) {
	// "shoe" backspaced to "sho" and finished with "w" is the command "show".
	got := runStream(t, []string{"user@r> shoe", "\b", "w"})
	want := DefaultTheme().GetColor(lexer.TokenCommand) + "w" + Reset
	if !strings.Contains(got, want) {
		t.Errorf("want %q in %q", want, got)
	}
}

func TestStreamModeCarriesThroughATable(t *testing.T) {
	// A row alone has too few signals to be recognized as show output.
	row := "10.0.0.1 65001 Establ\n"
	good := DefaultTheme().GetColor(lexer.TokenStateGood) + "Establ" + Reset

	if got := runStream(t, []string{row}); strings.Contains(got, good) {
		t.Fatalf("row without a table should not be show output: %q", got)
	}

	got := runStream(t, []string{"Peer  AS  InPkt  State\n", row})
	if !strings.Contains(got, good) {
		t.Errorf("row inside a table should be show output: %q", got)
	}
}

func TestStreamPromptEndsMode(t *testing.T) {
	row := "10.0.0.1 65001 Establ\n"
	good := DefaultTheme().GetColor(lexer.TokenStateGood) + "Establ" + Reset

	got := runStream(t, []string{"Peer  AS  InPkt  State\n", "user@r> show configuration\n", row})
	if strings.Contains(got, good) {
		t.Errorf("show mode should end at the prompt: %q", got)
	}
}

func TestStreamConfigSignalEndsShowMode(t *testing.T) {
	line := "unknown-word another-word\n"
	value := DefaultTheme().GetColor(lexer.TokenValue) + "another-word" + Reset

	got := runStream(t, []string{"Peer  AS  InPkt  State\n", "set system host-name r1\n", line})
	if !strings.Contains(got, value) {
		t.Errorf("config line should end show mode: %q", got)
	}
}

func TestStreamEscapeAcrossHoldLimitRead(t *testing.T) {
	// A long line in one write keeps an escape whole wherever it falls.
	escapes := []string{"\033[10D", "\033]0;user@router\007"}
	for _, esc := range escapes {
		for offset := 1; offset < len(esc); offset++ {
			input := strings.Repeat("x", escapeHoldLimit+1-offset) + esc + "set system"
			assertPreserved(t, input, []string{input})
		}
	}
}

func TestStreamOversizedStringIsNotColored(t *testing.T) {
	// A clipboard OSC can exceed the hold limit. It must reach the terminal
	// unchanged, and highlighting must resume after it.
	payload := strings.Repeat("set ", escapeHoldLimit)
	osc := "\033]52;c;" + payload + "\007"
	input := "show " + osc + "set system"

	for _, size := range []int{1000, 3999, len(input)} {
		got := runStream(t, chunk(input, size))
		if !strings.Contains(got, osc) {
			t.Fatalf("chunk size %d: OSC payload was changed", size)
		}
		want := DefaultTheme().GetColor(lexer.TokenCommand) + "set" + Reset
		if !strings.HasPrefix(got[strings.Index(got, osc)+len(osc):], want) {
			t.Errorf("chunk size %d: highlighting did not resume after the OSC", size)
		}
	}
}

func TestStreamOversizedEscapeIsNotHeld(t *testing.T) {
	// An unterminated sequence may never finish, so output must not stall.
	var out bytes.Buffer
	s := New().NewStream(&out)
	input := "\033]52;c;" + strings.Repeat("A", escapeHoldLimit+100)
	if _, err := s.Write([]byte(input)); err != nil {
		t.Fatal(err)
	}
	if out.String() != input {
		t.Errorf("wrote %d bytes before Flush, want %d", out.Len(), len(input))
	}
}

func TestStreamFlushWritesHeldBytes(t *testing.T) {
	var out bytes.Buffer
	s := New().NewStream(&out)
	if _, err := s.Write([]byte("\x1b[1")); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Fatalf("unfinished escape was written early: %q", out.String())
	}
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	if out.String() != "\x1b[1" {
		t.Errorf("Flush wrote %q", out.String())
	}
}

func TestStreamKeepsCharactersWhole(t *testing.T) {
	const input = "set description Tromsø→Bodø 日本 😀\n"
	for size := 1; size <= 5; size++ {
		output := runStream(t, chunk(input, size))
		if !utf8.ValidString(output) {
			t.Errorf("chunk size %d: color code inside a character: %q", size, output)
		}
		assertPreserved(t, input, chunk(input, size))
	}

	// Bytes that aren't UTF-8 pass through too.
	assertPreserved(t, "set \xe5\xf0\x9f a\xff\n\xf0\x9f", chunk("set \xe5\xf0\x9f a\xff\n\xf0\x9f", 1))
}

func TestStreamBackspaceRemovesWholeCharacter(t *testing.T) {
	if got, want := runStream(t, []string{"ø\b", "set"}), "\b"+runStream(t, []string{"set"}); !strings.HasSuffix(got, want) {
		t.Errorf("got %q, want it to end with %q", got, want)
	}
}

func TestStreamCommentAcrossLines(t *testing.T) {
	theme := DefaultTheme()
	inComment := func(output, text string) bool {
		return strings.Contains(output, theme.GetColor(lexer.TokenComment)+text)
	}
	tests := []struct {
		name  string
		input string
		want  bool // whether "set" is part of a comment
	}{
		{"continued", "/* core\n   set system\n*/\n", true},
		{"continued after an empty line", "    /* core\r\n\r\nset system */\r\n", true},
		{"closed", "/* core\n link */\nset system\n", false},
		{"closed on its line", "/* core */\nset system\n", false},
		{"not at the start of a line", "ls /*\nset system\n", false},
		{"ended by a prompt", "/* core\nuser@r1> \nset system\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := runStream(t, strings.SplitAfter(tt.input, "\n"))
			if got := inComment(output, "set") || inComment(output, "   set"); got != tt.want {
				t.Errorf("set in a comment = %v, want %v: %q", got, tt.want, output)
			}
			assertPreserved(t, tt.input, chunk(tt.input, 3))
		})
	}
}

func TestStreamModeFollowsTypedCommand(t *testing.T) {
	theme := DefaultTheme()
	good := theme.GetColor(lexer.TokenStateGood) + "up"
	bad := theme.GetColor(lexer.TokenStateBad) + "down"
	command := theme.GetColor(lexer.TokenCommand) + "up"
	const output = "  State up set 1; link down {\r\n"

	tests := []struct {
		name  string
		typed string
		want  string
	}{
		{"show command", "user@r1> show interfaces\r\n", good},
		{"abbreviated", "user@r1> sh int\r\n", good},
		{"run in configuration mode", "[edit]\r\nuser@r1# run show interfaces\r\n", good},
		{"backspace", "user@r1> set\b \b\b \b\b \bshow route\r\n", good},
		{"redrawn line", "user@r1> sh\ruser@r1> show route\r\n", good},
		{"show configuration", "user@r1> show configuration\r\n", command},
		{"show in configuration mode", "user@r1# show interfaces\r\n", command},
		{"other command", "user@r1> request support\r\n", command},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, size := range []int{1, len(tt.typed)} {
				got := runStream(t, append(chunk(tt.typed, size), output))
				if !strings.Contains(got, tt.want) {
					t.Errorf("chunk size %d: output is missing %q: %q", size, tt.want, got)
				}
				if tt.want == good && !strings.Contains(got, bad) {
					t.Errorf("chunk size %d: down is not colored as bad: %q", size, got)
				}
			}
		})
	}
}

func TestDetectingStreamKeepsModeOfUndetectedHeader(t *testing.T) {
	var out bytes.Buffer
	h := New()
	writeAll(t, h.NewDetectingStream(&out), []string{"Name   State   Flags\n", "ge-0/0/0 up\n"})
	if want := h.theme.GetColor(lexer.TokenStateGood) + "up"; !strings.Contains(out.String(), want) {
		t.Errorf("row lost the header's show mode: %q", out.String())
	}
}

func TestStreamLeavesRemoteStylingAlone(t *testing.T) {
	const text = "set system"
	untouched := map[string]string{
		"reverse video":         "\x1b[7m",
		"color":                 "\x1b[01;32m",
		"256 colors":            "\x1b[38;5;0m",
		"RGB background":        "\x1b[48;2;0;0;0m",
		"RGB with colons":       "\x1b[38:2::0:0:0m",
		"bold after a reset":    "\x1b[0;1m",
		"one of two turned off": "\x1b[1;4m\x1b[24m",
		"full-screen program":   "\x1b[?1049h\x1b[m",
	}
	for name, before := range untouched {
		if got := runStream(t, []string{before + text}); got != before+text {
			t.Errorf("%s: got %q, want it unchanged", name, got)
		}
	}

	colored := map[string]string{
		"reset":                  "\x1b[7m\x1b[0m",
		"empty reset":            "\x1b[1;31m\x1b[m",
		"attributes turned off":  "\x1b[1;3;5;7;31;41m\x1b[22;23;25;27;39;49m",
		"full-screen left":       "\x1b[?1049h\x1b[?1049l",
		"terminal reset":         "\x1b[7m\x1b[?1049h\x1bc",
		"keyboard setting":       "\x1b[>4;2m",
		"other private sequence": "\x1b[?25h",
	}
	want := runStream(t, []string{text})
	for name, before := range colored {
		if got := runStream(t, []string{before + text}); got != before+want {
			t.Errorf("%s: got %q, want %q", name, got, before+want)
		}
	}
}

// failingWriter fails every write.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestStreamReportsWriteErrors(t *testing.T) {
	s := New().NewStream(failingWriter{})
	if _, err := s.Write([]byte("set system")); err == nil {
		t.Error("Write hid the writer's error")
	}
}

func TestDetectingStream(t *testing.T) {
	var out bytes.Buffer
	s := New().NewDetectingStream(&out)
	for _, line := range []string{"plain text\n", "\x1b[1mbold\x1b[0m text\n", "set system\n", "plain text\n"} {
		if _, err := s.Write([]byte(line)); err != nil {
			t.Fatal(err)
		}
	}

	got := out.String()
	if !strings.HasPrefix(got, "plain text\n\x1b[1mbold\x1b[0m text\n") {
		t.Errorf("text before JunOS should pass through unchanged: %q", got)
	}
	want := DefaultTheme().GetColor(lexer.TokenCommand) + "set" + Reset
	if !strings.Contains(got, want) {
		t.Errorf("JunOS line should be highlighted: %q", got)
	}
	if strings.HasSuffix(got, "\nplain text\n") {
		t.Errorf("detection should stick for later lines: %q", got)
	}
}
