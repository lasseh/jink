package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"

	"github.com/creack/pty"
	"golang.org/x/term"
)

// ttyRun is a jink process running on a PTY.
type ttyRun struct {
	t         *testing.T
	cmd       *exec.Cmd
	ptmx, tty *os.File
	before    *term.State
	output    bytes.Buffer
	copied    chan struct{}
}

// startOnTTY starts jink with its standard streams on a new 40x132 PTY. The
// caller can replace a stream through setup.
func startOnTTY(t *testing.T, setup func(*exec.Cmd), args ...string) *ttyRun {
	t.Helper()
	ptmx, tty, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	if err := pty.Setsize(ptmx, &pty.Winsize{Rows: 40, Cols: 132}); err != nil {
		t.Fatal(err)
	}
	before, err := term.GetState(int(tty.Fd()))
	if err != nil {
		t.Fatal(err)
	}

	r := &ttyRun{t: t, cmd: jink(args...), ptmx: ptmx, tty: tty, before: before, copied: make(chan struct{})}
	r.cmd.Stdin, r.cmd.Stdout, r.cmd.Stderr = tty, tty, tty
	if setup != nil {
		setup(r.cmd)
	}
	if err := r.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() {
		defer close(r.copied)
		_, _ = io.Copy(&r.output, ptmx)
	}()
	return r
}

// wait waits for jink to exit and returns what the terminal showed and jink's
// exit code. It fails the test when the terminal isn't back in its old state.
func (r *ttyRun) wait() (output string, code int) {
	r.t.Helper()
	err := r.cmd.Wait()
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		r.t.Fatal(err)
	}

	after, err := term.GetState(int(r.tty.Fd()))
	if err != nil {
		r.t.Fatal(err)
	}
	if !reflect.DeepEqual(r.before, after) {
		r.t.Error("terminal was not restored")
	}

	_ = r.tty.Close()
	<-r.copied
	_ = r.ptmx.Close()
	return r.output.String(), r.cmd.ProcessState.ExitCode()
}

func TestWrapHighlightsOnTTY(t *testing.T) {
	output, code := startOnTTY(t, nil, "--color=always", "echo", "set system").wait()
	if code != 0 {
		t.Errorf("exit code %d, want 0", code)
	}
	if !strings.Contains(output, "\033[") || !strings.Contains(output, "system") {
		t.Errorf("output is not highlighted: %q", output)
	}
}

func TestWrapPropagatesExitCode(t *testing.T) {
	if _, code := startOnTTY(t, nil, "sh", "-c", "exit 7").wait(); code != 7 {
		t.Errorf("exit code %d, want 7", code)
	}
}

func TestWrapPassesKeystrokes(t *testing.T) {
	r := startOnTTY(t, nil, "--color=always", "sh", "-c", "read line; echo got $line")
	if _, err := r.ptmx.WriteString("hello\r"); err != nil {
		t.Fatal(err)
	}
	if output, _ := r.wait(); !strings.Contains(output, "got") {
		t.Errorf("typed text did not reach the command: %q", output)
	}
}
