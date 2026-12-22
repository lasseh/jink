package highlighter

import (
	"bytes"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/lasseh/jink/lexer"
)

const (
	// escapeHoldLimit caps an unfinished escape sequence held for the next
	// write. One longer than this may never finish, so it isn't held.
	escapeHoldLimit = 4000

	// lineContextLimit caps the text kept for lexing the rest of a line, which
	// bounds the work per write on very long lines.
	lineContextLimit = 1024

	commentStart = "/*"
)

// Stream highlights a byte stream that arrives in arbitrary chunks, such as PTY
// output. It owns the boundaries a chunk can fall on: escape sequences are kept
// whole, text is lexed knowing what came earlier on its line, and the parse mode
// carries from line to line, so a row of a show table is lexed as part of the
// table. A show command typed at a prompt sets the mode for all of its output.
//
// Text is written as soon as it arrives, because an interactive session needs
// every keystroke echoed. A word split across writes therefore gets its color
// from what was known at the time, so colors can differ between chunkings of
// the same bytes when a split falls inside a word. The bytes themselves never
// change, apart from the color codes added around them.
//
// Text that the remote program styles itself, or shows full-screen, is left as
// it is.
//
// A Stream is not safe for concurrent use.
type Stream struct {
	h            *Highlighter
	w            io.Writer
	requireJunOS bool            // leave text uncolored until it looks like JunOS
	held         []byte          // unfinished escape sequence or character
	inString     bool            // inside a string sequence too long to hold
	line         []byte          // text already written on the current line
	mode         lexer.ParseMode // mode carried over from earlier lines
	commanded    bool            // mode comes from a typed command, not from detection
	inComment    bool            // the line started inside a /* */ comment
	commentOpen  bool            // the line so far ends inside a /* */ comment
	remote       remoteStyle     // styling the remote program does itself
}

// NewStream returns a Stream that highlights everything written to it and
// writes the result to w.
func (h *Highlighter) NewStream(w io.Writer) *Stream {
	return &Stream{h: h, w: w}
}

// NewDetectingStream returns a Stream that passes text through unchanged until
// a line looks like JunOS, and highlights from that line on.
func (h *Highlighter) NewDetectingStream(w io.Writer) *Stream {
	return &Stream{h: h, w: w, requireJunOS: true}
}

// Write highlights p and writes the result to the underlying writer. An escape
// sequence or UTF-8 character cut off at the end of p is held until the next
// Write or Flush.
func (s *Stream) Write(p []byte) (int, error) {
	data := p
	if len(s.held) > 0 {
		data = slices.Concat(s.held, p)
		s.held = nil
	}

	var out bytes.Buffer
	if s.inString {
		data = s.passString(&out, data)
	}

	text := string(data)
	k := incompleteEscapeStart(text)
	if k < 0 {
		k = incompleteRuneStart(text)
		s.writeComplete(&out, text[:k])
		s.held = []byte(text[k:])
	} else {
		s.writeComplete(&out, text[:k])
		rest := text[k:]
		if len(rest) > escapeHoldLimit {
			out.WriteString(rest)
			s.inString = isStringEscape(rest)
		} else {
			s.held = []byte(rest)
		}
	}

	if _, err := s.w.Write(out.Bytes()); err != nil {
		return 0, err
	}
	return len(p), nil
}

// Flush writes any held bytes unchanged. Call it when the stream ends.
func (s *Stream) Flush() error {
	if len(s.held) == 0 {
		return nil
	}
	_, err := s.w.Write(s.held)
	s.held = nil
	return err
}

// passString copies the rest of a string sequence too long to hold and returns
// what follows it. The terminal is still consuming that sequence, so none of it
// can be colored. A closing ESC is left for the escape scanner.
func (s *Stream) passString(out *bytes.Buffer, data []byte) []byte {
	i := bytes.IndexAny(data, "\a\x1b")
	if i < 0 {
		out.Write(data)
		return nil
	}
	s.inString = false
	if data[i] == belChar {
		i++
	}
	out.Write(data[:i])
	return data[i:]
}

// writeComplete highlights data that holds only complete escape sequences.
func (s *Stream) writeComplete(out *bytes.Buffer, data string) {
	if !HasANSI(data) {
		s.writeText(out, data)
		return
	}
	for _, seg := range extractSegments(data) {
		if seg.isEscape {
			out.WriteString(seg.text)
			s.remote.update(seg.text)
		} else {
			s.writeText(out, seg.text)
		}
	}
}

// writeText highlights text between escape sequences. Characters that move the
// cursor are written as they are, and tracked to keep the line context accurate.
func (s *Stream) writeText(out *bytes.Buffer, text string) {
	for text != "" {
		i := strings.IndexAny(text, "\r\n\b")
		if i < 0 {
			s.writeRun(out, text)
			return
		}
		s.writeRun(out, text[:i])
		out.WriteByte(text[i])
		if text[i] != '\b' {
			if mode := lexer.CommandMode(string(s.line)); mode != lexer.ParseModeAuto {
				s.mode, s.commanded = mode, true
			}
			s.endLine()
		} else if len(s.line) > 0 {
			_, size := utf8.DecodeLastRune(s.line)
			s.line = s.line[:len(s.line)-size]
		}
		text = text[i+1:]
	}
}

// writeRun highlights a run of text within one line. It lexes the whole line so
// far, so the run is classified in context, and renders only the new part.
func (s *Stream) writeRun(out *bytes.Buffer, run string) {
	if run == "" {
		return
	}

	line := string(s.line) + run

	// A prompt ends the previous command's output, so its mode ends here too.
	// Before detection the mode still counts: a table header can set it without
	// looking like JunOS itself.
	if lexer.IsPrompt(line) {
		s.mode, s.commanded = lexer.ParseModeAuto, false
		s.inComment = false
	} else if mode := lexer.DetectMode(line); mode != lexer.ParseModeAuto && !s.commanded {
		s.mode = mode
	}

	if s.requireJunOS && !lexer.IsJunOS(line) {
		out.WriteString(run)
		s.remember(run)
		return
	}
	s.requireJunOS = false

	if s.remote.active() {
		out.WriteString(run)
		s.commentOpen = s.inComment
		s.remember(run)
		return
	}

	skip := len(s.line)
	if s.inComment {
		line = commentStart + line
		skip += len(commentStart)
	}
	tokens := tokenize(line, s.mode)
	s.commentOpen = s.mode != lexer.ParseModeShow && endsInComment(tokens)
	out.WriteString(s.h.renderTokens(tokens, skip))
	s.remember(run)
}

// remember adds run to the line context.
func (s *Stream) remember(run string) {
	s.line = append(s.line, run...)
	if len(s.line) > lineContextLimit {
		s.endLine()
	}
}

// endLine drops the line context, except for a comment that is still open.
func (s *Stream) endLine() {
	if len(s.line) > 0 {
		s.inComment = s.commentOpen
	}
	s.line = s.line[:0]
}

// endsInComment reports whether tokens end inside a /* */ comment that began
// the line, as JunOS comments do. "ls /*" in a shell doesn't count.
func endsInComment(tokens []lexer.Token) bool {
	for i, token := range tokens {
		if strings.TrimSpace(token.Value) != "" {
			comment := token.Value
			return i == len(tokens)-1 && strings.HasPrefix(comment, commentStart) &&
				(len(comment) < len("/**/") || !strings.HasSuffix(comment, "*/"))
		}
	}
	return false
}

// incompleteRuneStart returns the index where a UTF-8 character cut off at the
// end of text begins, or len(text) if there is none.
func incompleteRuneStart(text string) int {
	for i := len(text) - 1; i >= 0 && i > len(text)-utf8.UTFMax; i-- {
		if utf8.RuneStart(text[i]) {
			if !utf8.FullRuneInString(text[i:]) {
				return i
			}
			break
		}
	}
	return len(text)
}

// isStringEscape reports whether sequence is a string sequence, which runs
// until BEL or ST.
func isStringEscape(sequence string) bool {
	return len(sequence) > 1 && strings.IndexByte("]PX^_", sequence[1]) >= 0
}
