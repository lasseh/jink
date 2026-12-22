package main

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/creack/pty"
	"golang.org/x/term"

	"github.com/lasseh/jink/highlighter"
	"github.com/lasseh/jink/lexer"
)

// ttyRun is a jink process running on a PTY.
type ttyRun struct {
	t         *testing.T
	cmd       *exec.Cmd
	ptmx, tty *os.File
	before    *term.State
	output    bytes.Buffer
	ready     chan struct{} // closed when the output contains "ready"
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

	r := &ttyRun{t: t, cmd: jink(args...), ptmx: ptmx, tty: tty, before: before, ready: make(chan struct{}), copied: make(chan struct{})}
	r.cmd.Stdin, r.cmd.Stdout, r.cmd.Stderr = tty, tty, tty
	if setup != nil {
		setup(r.cmd)
	}
	if err := r.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() {
		defer close(r.copied)
		buf := make([]byte, 4096)
		for ready := false; ; {
			n, err := ptmx.Read(buf)
			r.output.Write(buf[:n])
			if !ready && bytes.Contains(r.output.Bytes(), []byte("ready")) {
				ready = true
				close(r.ready)
			}
			if err != nil {
				return
			}
		}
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

func TestNoColorOnTTY(t *testing.T) {
	for value, colored := range map[string]bool{"": true, "1": false} {
		setup := func(c *exec.Cmd) { c.Env = append(c.Env, "NO_COLOR="+value) }
		output, _ := startOnTTY(t, setup, "echo", "set").wait()
		if got := strings.Contains(output, "\033["); got != colored {
			t.Errorf("NO_COLOR=%q: colored = %v, want %v", value, got, colored)
		}
	}
}

func TestWrapPropagatesExitCode(t *testing.T) {
	if _, code := startOnTTY(t, nil, "sh", "-c", "exit 7").wait(); code != 7 {
		t.Errorf("exit code %d, want 7", code)
	}
}

func TestWrapRestoresTerminalOnSignal(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP} {
		t.Run(sig.String(), func(t *testing.T) {
			r := startOnTTY(t, nil, "sh", "-c", "echo ready; exec sleep 20")
			<-r.ready
			if err := r.cmd.Process.Signal(sig); err != nil {
				t.Fatal(err)
			}
			if _, code := r.wait(); code != 128+int(sig) {
				t.Errorf("exit code %d, want %d", code, 128+int(sig))
			}
		})
	}
}

func TestWrapReportsSignalDeath(t *testing.T) {
	if _, code := startOnTTY(t, nil, "sh", "-c", "kill -9 $$").wait(); code != 137 {
		t.Errorf("exit code %d, want 137", code)
	}
}

func TestWrapSetsSizeBeforeStart(t *testing.T) {
	if output, _ := startOnTTY(t, nil, "-n", "stty", "size").wait(); output != "40 132\r\n" {
		t.Errorf("stty size = %q, want 40 132", output)
	}
}

func TestWrapDoesNotWaitForBackgroundProcess(t *testing.T) {
	start := time.Now()
	output, _ := startOnTTY(t, nil, "-n", "sh", "-c", `trap "" HUP; sleep 5 & seq 1 20000`).wait()
	if elapsed := time.Since(start); elapsed > 4*time.Second {
		t.Errorf("took %v, want no wait for the background process", elapsed)
	}
	if !strings.HasSuffix(output, "\n19999\r\n20000\r\n") {
		t.Errorf("output was cut off, it ends with %q", output[max(0, len(output)-40):])
	}
}

func TestWrapKeepsRedirectedStreamsApart(t *testing.T) {
	const script = `printf 'set a\nset b\n'; echo oops >&2; exit 7`
	var stdout, stderr bytes.Buffer

	for name, setup := range map[string]func(*exec.Cmd){
		"stdout": func(c *exec.Cmd) { c.Stdout, c.Stderr = &stdout, &stderr },
		"stderr": func(c *exec.Cmd) { c.Stderr = &stderr },
	} {
		t.Run(name, func(t *testing.T) {
			stdout.Reset()
			stderr.Reset()
			shown, code := startOnTTY(t, setup, "sh", "-c", script).wait()
			if code != 7 {
				t.Errorf("exit code %d, want 7", code)
			}
			if stderr.String() != "oops\n" || strings.Contains(shown, "oops") {
				t.Errorf("stderr %q, terminal %q: want oops only in stderr", stderr.String(), shown)
			}
			if name == "stdout" && stdout.String() != "set a\nset b\n" {
				t.Errorf("stdout = %q, want the command's bytes unchanged", stdout.String())
			}
		})
	}
}

func TestWrapWithoutTTY(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"piped input", []string{"cat"}, "set system\n\x00\xff\r\n"},
		{"color forced", []string{"--color=always", "echo", "set"}, highlighter.DefaultTheme().GetColor(lexer.TokenCommand) + "set" + highlighter.Reset + "\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := jink(tt.args...)
			cmd.Stdin = strings.NewReader("set system\n\x00\xff\r\n")
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%v: %s", err, output)
			}
			if string(output) != tt.want {
				t.Errorf("got %q, want %q", output, tt.want)
			}
		})
	}
}

func TestWrapWithoutTTYForwardsSIGTERM(t *testing.T) {
	cmd := jink("sh", "-c", `trap 'echo bye; exit 3' TERM; echo ready; while :; do sleep 0.05; done`)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	lines := bufio.NewReader(stdout)
	if line, err := lines.ReadString('\n'); line != "ready\n" {
		t.Fatalf("got %q, %v", line, err)
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	rest, _ := io.ReadAll(lines)
	_ = cmd.Wait()
	if string(rest) != "bye\n" || cmd.ProcessState.ExitCode() != 3 {
		t.Errorf("got %q and exit code %d, want bye and 3", rest, cmd.ProcessState.ExitCode())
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
