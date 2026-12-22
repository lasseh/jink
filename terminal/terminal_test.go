package terminal

import (
	"bytes"
	"io"
	"strings"
	"sync"
	"testing"
	"testing/iotest"

	"github.com/lasseh/jink/highlighter"
	"github.com/lasseh/jink/lexer"
)

func TestSetDebug(t *testing.T) {
	// Reset to known state
	SetDebug(false)

	if IsDebug() {
		t.Error("expected debug to be false after SetDebug(false)")
	}

	SetDebug(true)
	if !IsDebug() {
		t.Error("expected debug to be true after SetDebug(true)")
	}

	SetDebug(false)
	if IsDebug() {
		t.Error("expected debug to be false after SetDebug(false)")
	}
}

func TestDebugConcurrency(_ *testing.T) {
	// Test that SetDebug and IsDebug are safe for concurrent use
	var wg sync.WaitGroup

	// Run multiple goroutines toggling and reading debug
	for i := 0; i < 100; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			SetDebug(true)
			SetDebug(false)
		}()
		go func() {
			defer wg.Done()
			_ = IsDebug()
		}()
	}

	wg.Wait()
	// If we get here without race detector complaints, the test passes
}

func TestNew(t *testing.T) {
	term := New("echo", "hello")
	if term == nil {
		t.Fatal("New() returned nil")
	}
	if term.cmd == nil {
		t.Error("cmd should not be nil")
	}
	if term.highlighter == nil {
		t.Error("highlighter should not be nil")
	}
	if !term.enabled {
		t.Error("highlighting should be enabled by default")
	}
}

func TestSetTheme(t *testing.T) {
	term := New("echo", "test")
	theme := highlighter.MonokaiTheme()
	term.SetTheme(theme)

	var output bytes.Buffer
	term.processOutput(strings.NewReader("set"), &output)
	want := theme.GetColor(lexer.TokenCommand) + "set" + highlighter.Reset
	if output.String() != want {
		t.Errorf("after SetTheme(Monokai): got %q, want %q", output.String(), want)
	}
}

func TestSetEnabled(t *testing.T) {
	term := New("echo", "test")

	if !term.enabled {
		t.Error("should be enabled by default")
	}

	term.SetEnabled(false)
	if term.enabled {
		t.Error("should be disabled after SetEnabled(false)")
	}

	term.SetEnabled(true)
	if !term.enabled {
		t.Error("should be enabled after SetEnabled(true)")
	}
}

func TestProcessOutputBasic(t *testing.T) {
	term := New("echo", "test")
	term.SetEnabled(false) // Disable for simpler testing

	input := "line1\nline2\nline3\n"
	reader := strings.NewReader(input)
	var output bytes.Buffer

	term.processOutput(reader, &output)

	if output.String() != input {
		t.Errorf("expected %q, got %q", input, output.String())
	}
}

func TestProcessOutputPartialLine(t *testing.T) {
	term := New("echo", "test")
	term.SetEnabled(false)

	// Simulate a prompt without newline
	input := "user@router> "
	reader := strings.NewReader(input)
	var output bytes.Buffer

	term.processOutput(reader, &output)

	if output.String() != input {
		t.Errorf("expected %q, got %q", input, output.String())
	}
}

func TestProcessOutputEscapeSplitAcrossReads(t *testing.T) {
	// A PTY read can end in the middle of an escape sequence. The partial
	// sequence must be held for the next read, not highlighted as text.
	term := New("echo", "test")
	escapes := []string{"\033[10D", "\033]0;user@router\007", "\033]0;title\033\\"}
	input := "abc " + strings.Join(escapes, "set system ") + "xyz"

	var output bytes.Buffer
	term.processOutput(iotest.OneByteReader(strings.NewReader(input)), &output)

	got := output.String()
	for _, esc := range escapes {
		if !strings.Contains(got, esc) {
			t.Errorf("escape %q was broken by read splitting; output: %q", esc, got)
		}
	}
	if highlighter.StripANSI(got) != highlighter.StripANSI(input) {
		t.Errorf("visible text changed:\n  input:  %q\n  output: %q", highlighter.StripANSI(input), highlighter.StripANSI(got))
	}
}

func TestProcessOutputLargeBuffer(t *testing.T) {
	term := New("echo", "test")
	term.SetEnabled(false)

	largeLine := strings.Repeat("x", readBufferSize+100)
	reader := strings.NewReader(largeLine)
	var output bytes.Buffer

	term.processOutput(reader, &output)

	if output.String() != largeLine {
		t.Errorf("expected %d chars, got %d chars", len(largeLine), len(output.String()))
	}
}

func TestProcessOutputWithHighlighting(t *testing.T) {
	term := New("echo", "test")
	term.SetEnabled(true)

	input := "set interfaces ge-0/0/0\n"
	reader := strings.NewReader(input)
	var output bytes.Buffer

	term.processOutput(reader, &output)

	// Output should contain ANSI codes
	if !strings.Contains(output.String(), "\033[") {
		t.Error("output should contain ANSI escape codes when highlighting is enabled")
	}

	// Content should be preserved
	stripped := highlighter.StripANSI(output.String())
	if stripped != input {
		t.Errorf("stripped output %q should equal input %q", stripped, input)
	}
}

// mockReader allows testing error handling in processOutput.
type mockReader struct {
	data    []byte
	pos     int
	errAt   int
	errOnce error
}

func (m *mockReader) Read(p []byte) (n int, err error) {
	if m.pos >= len(m.data) {
		return 0, io.EOF
	}
	if m.errAt >= 0 && m.pos >= m.errAt && m.errOnce != nil {
		err := m.errOnce
		m.errOnce = nil
		return 0, err
	}
	n = copy(p, m.data[m.pos:])
	m.pos += n
	return n, nil
}

func TestProcessOutputHandlesErrors(t *testing.T) {
	term := New("echo", "test")
	term.SetEnabled(false)

	// Test that processOutput handles EOF gracefully
	reader := &mockReader{data: []byte("test\n"), errAt: -1}
	var output bytes.Buffer

	term.processOutput(reader, &output)

	if output.String() != "test\n" {
		t.Errorf("expected 'test\\n', got %q", output.String())
	}
}
