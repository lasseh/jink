// Package terminal runs a command in a PTY and highlights its output.
package terminal

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/creack/pty"
	"golang.org/x/sys/unix"
	"golang.org/x/term"

	"github.com/lasseh/jink/highlighter"
)

// readBufferSize is the size of the read buffer from the PTY.
const readBufferSize = 32 * 1024

var (
	debug   bool
	debugMu sync.RWMutex
)

// SetDebug enables or disables debug output to stderr.
func SetDebug(enabled bool) {
	debugMu.Lock()
	defer debugMu.Unlock()
	debug = enabled
}

// IsDebug returns whether debug mode is enabled.
func IsDebug() bool {
	debugMu.RLock()
	defer debugMu.RUnlock()
	return debug
}

// Terminal wraps a command in a PTY and applies syntax highlighting to its output.
type Terminal struct {
	cmd         *exec.Cmd
	highlighter *highlighter.Highlighter
	enabled     bool
}

// New creates a new Terminal for the given command.
func New(name string, args ...string) *Terminal {
	// The wrapped command is long-lived; its lifecycle (start, resize signals,
	// wait) is owned by Run(). Threading a context through this constructor
	// would change the public API without giving us cancellation we can act on.
	cmd := exec.Command(name, args...) //nolint:noctx // lifecycle managed by Run()
	return &Terminal{
		cmd:         cmd,
		highlighter: highlighter.New(),
		enabled:     true,
	}
}

// SetTheme changes the highlighting theme.
func (t *Terminal) SetTheme(theme *highlighter.Theme) {
	t.highlighter.SetTheme(theme)
}

// SetEnabled enables or disables highlighting.
func (t *Terminal) SetEnabled(enabled bool) {
	t.enabled = enabled
}

// Run starts the command and processes its output with highlighting. The command
// gets a PTY only when stdin and stdout are both terminals.
func (t *Terminal) Run() error {
	if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
		return t.runDirect()
	}
	if !isTerminal(os.Stderr) {
		t.cmd.Stderr = os.Stderr // redirected, so keep it apart from the output
	}

	resized := make(chan os.Signal, 1)
	signal.Notify(resized, syscall.SIGWINCH)
	defer signal.Stop(resized)
	killed := make(chan os.Signal, 1)
	signal.Notify(killed, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(killed)

	size, err := pty.GetsizeFull(os.Stdin)
	if err != nil {
		return fmt.Errorf("reading terminal size: %w", err)
	}
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return fmt.Errorf("setting raw mode: %w", err)
	}
	defer func() {
		if err := term.Restore(int(os.Stdin.Fd()), oldState); err != nil && IsDebug() {
			fmt.Fprintf(os.Stderr, "[DEBUG] Error restoring terminal: %v\n", err)
		}
	}()

	ptmx, err := startPTY(t.cmd, size)
	if err != nil {
		return fmt.Errorf("starting pty: %w", err)
	}
	defer func() {
		if err := ptmx.Close(); err != nil && IsDebug() {
			fmt.Fprintf(os.Stderr, "[DEBUG] Error closing pty: %v\n", err)
		}
	}()

	// Copy stdin to PTY
	go func() {
		if _, err := io.Copy(ptmx, os.Stdin); err != nil && IsDebug() {
			fmt.Fprintf(os.Stderr, "[DEBUG] Error copying stdin: %v\n", err)
		}
	}()

	// Copy PTY to stdout with highlighting
	output := &ptyOutput{File: ptmx}
	copied := make(chan struct{})
	go func() {
		t.processOutput(output, os.Stdout)
		close(copied)
	}()

	finished := make(chan error, 1)
	go func() {
		err := t.cmd.Wait()
		output.drain()
		<-copied
		finished <- err
	}()

	for {
		select {
		case <-resized:
			if err := pty.InheritSize(os.Stdin, ptmx); err != nil && IsDebug() {
				fmt.Fprintf(os.Stderr, "[DEBUG] Error resizing pty: %v\n", err)
			}
		case sig := <-killed:
			// Closing the PTY hangs up the command.
			return SignalError{sig.(syscall.Signal)}
		case err := <-finished:
			if err != nil {
				return fmt.Errorf("command finished: %w", err)
			}
			return nil
		}
	}
}

// SignalError reports that Run stopped because this process got a signal.
type SignalError struct {
	Signal syscall.Signal
}

func (e SignalError) Error() string {
	return "stopped by signal: " + e.Signal.String()
}

// drainTimeout is how long the PTY has to stay quiet, once the command has
// exited, to count as finished.
const drainTimeout = 100 * time.Millisecond

// ptyOutput reads a command's output from its PTY. On Linux the PTY stays open
// until every process using it is gone, so a background process would keep Run
// waiting. After drain, a quiet PTY ends the output too.
type ptyOutput struct {
	*os.File
	draining atomic.Bool
}

func (o *ptyOutput) Read(p []byte) (int, error) {
	for {
		draining := o.draining.Load()
		if draining {
			_ = o.SetReadDeadline(time.Now().Add(drainTimeout))
		}
		n, err := o.File.Read(p)
		if draining || !errors.Is(err, os.ErrDeadlineExceeded) {
			return n, err
		}
	}
}

// drain is called when the command has exited. The deadline also wakes a Read
// that is already waiting. macOS supports no deadline here and needs none: it
// closes the PTY when the command exits.
func (o *ptyOutput) drain() {
	o.draining.Store(true)
	_ = o.SetReadDeadline(time.Now().Add(drainTimeout))
}

// startPTY starts cmd on a new PTY of the given size.
func startPTY(cmd *exec.Cmd, size *pty.Winsize) (*os.File, error) {
	ptmx, err := pty.StartWithSize(cmd, size)
	if err != nil || runtime.GOOS != "linux" {
		return ptmx, err
	}

	// The pty package leaves the file in blocking mode, where read deadlines
	// don't work. A non-blocking duplicate supports them.
	defer func() { _ = ptmx.Close() }()
	fd, err := unix.FcntlInt(ptmx.Fd(), unix.F_DUPFD_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	if err := unix.SetNonblock(fd, true); err != nil {
		_ = unix.Close(fd)
		return nil, err
	}
	return os.NewFile(uintptr(fd), ptmx.Name()), nil
}

// runDirect runs the command on this process's own streams, so piped and
// redirected data passes through unchanged. Only stdout is highlighted.
func (t *Terminal) runDirect() error {
	t.cmd.Stdin, t.cmd.Stdout, t.cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	flush := func() error { return nil }
	if t.enabled {
		stream := t.highlighter.NewStream(os.Stdout)
		t.cmd.Stdout, flush = stream, stream.Flush
	}

	// The command decides how to end, and this process reports it. Ctrl-C and
	// Ctrl-\ reach the command from the terminal, the other signals don't.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(sigCh)

	if err := t.cmd.Start(); err != nil {
		return fmt.Errorf("starting command: %w", err)
	}
	finished := make(chan error, 1)
	go func() { finished <- t.cmd.Wait() }()
	for {
		select {
		case sig := <-sigCh:
			if sig == syscall.SIGTERM || sig == syscall.SIGHUP {
				_ = t.cmd.Process.Signal(sig) // fails only when it has already exited
			}
		case err := <-finished:
			return errors.Join(err, flush())
		}
	}
}

func isTerminal(f *os.File) bool {
	return term.IsTerminal(int(f.Fd()))
}

// processOutput reads from the PTY and writes the output, highlighted unless
// disabled. Each read is written straight away, so prompts and keystroke echoes
// appear immediately.
func (t *Terminal) processOutput(r io.Reader, w io.Writer) {
	var stream *highlighter.Stream
	if t.enabled {
		stream = t.highlighter.NewStream(w)
		w = stream
	}

	buf := make([]byte, readBufferSize)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			if IsDebug() {
				fmt.Fprintf(os.Stderr, "\n[DEBUG] Read %d bytes: %q\n", n, buf[:n])
			}
			if _, err := w.Write(buf[:n]); err != nil && IsDebug() {
				fmt.Fprintf(os.Stderr, "[DEBUG] Write error: %v\n", err)
			}
		}

		if err != nil {
			if IsDebug() && err != io.EOF {
				fmt.Fprintf(os.Stderr, "[DEBUG] Read error: %v\n", err)
			}
			break
		}
	}

	if stream != nil {
		if err := stream.Flush(); err != nil && IsDebug() {
			fmt.Fprintf(os.Stderr, "[DEBUG] Write error: %v\n", err)
		}
	}
}
