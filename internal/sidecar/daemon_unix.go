//go:build unix && !aix && !solaris

package sidecar

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

const (
	daemonSupported  = true
	daemonPollDelay  = 20 * time.Millisecond
	daemonDrainGrace = 25 * time.Millisecond
)

func daemonSocketPaths(cfg Config) (sockPath, lockPath string, err error) {
	python := cfg.Python
	if !strings.ContainsRune(python, filepath.Separator) {
		python, err = exec.LookPath(python)
		if err != nil {
			return "", "", err
		}
	}
	// Resolve the uncleaned path first: cleaning link/.. before following
	// link can select a different interpreter from the one exec runs.
	resolved, linkErr := filepath.EvalSymlinks(python)
	env := cfg.env()
	python, err = env.Abs(python)
	if err != nil {
		return "", "", err
	}
	// A venv uses the invocation path to find its pyvenv.cfg, even when
	// its interpreter is a symlink to the same binary as another venv.
	if linkErr != nil {
		resolved = python
	} else {
		resolved = absIfPossible(env, resolved)
	}
	hash := sha256.New()
	_, _ = io.WriteString(hash, python)
	for _, value := range [...]string{
		resolved,
		script,
		env.Getenv("SESAME_MODEL_CACHE"),
		absIfPossible(env, env.Getenv("SESAME_MODEL_CACHE")),
		env.Getenv("HF_HOME"),
		absIfPossible(env, env.Getenv("HF_HOME")),
		env.Getenv("HF_HUB_CACHE"),
		absIfPossible(env, env.Getenv("HF_HUB_CACHE")),
		env.Getenv("HUGGINGFACE_HUB_CACHE"),
		absIfPossible(env, env.Getenv("HUGGINGFACE_HUB_CACHE")),
	} {
		_, _ = io.WriteString(hash, "\x00")
		_, _ = io.WriteString(hash, value)
	}
	if cfg.Revision != "" {
		// Mixed in only when set, so a legacy installation keeps its daemon.
		_, _ = io.WriteString(hash, "\x00revision\x00")
		_, _ = io.WriteString(hash, cfg.Revision)
	}
	var digest [sha256.Size]byte
	name := "s-" + hex.EncodeToString(hash.Sum(digest[:0])[:6])
	dir := cfg.SocketDir
	if dir == "" {
		xdg := env.Getenv("XDG_RUNTIME_DIR")
		candidate := filepath.Join(xdg, "sesame-street-reader")
		if filepath.IsAbs(xdg) && len(filepath.Join(candidate, name+".sock")) <= 95 {
			dir = candidate
		} else {
			dir = filepath.Join("/tmp", fmt.Sprintf("ssr-%d", os.Getuid()))
		}
	}
	dir, err = env.Abs(dir)
	if err != nil {
		return "", "", err
	}
	sockPath = filepath.Join(dir, name+".sock")
	if len(sockPath) > 103 { // Darwin has a 104-byte sun_path, including the NUL.
		return "", "", fmt.Errorf("sidecar socket path is too long: %q", sockPath)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", "", err
	}
	fi, err := os.Lstat(dir)
	if err != nil {
		return "", "", err
	}
	stat, ok := fi.Sys().(*syscall.Stat_t)
	if !fi.IsDir() || !ok || int(stat.Uid) != os.Getuid() || fi.Mode().Perm()&0o077 != 0 {
		return "", "", fmt.Errorf("unsafe sidecar socket directory: %q", dir)
	}
	if err := syscall.Access(dir, 3); err != nil { // Require write and search access.
		return "", "", err
	}
	return sockPath, filepath.Join(dir, name+".lock"), nil
}

func absIfPossible(env hostenv.Env, path string) string {
	if path != "" && !filepath.IsAbs(path) {
		if abs, err := env.Abs(path); err == nil {
			return abs
		}
	}
	return path
}

func dialDaemon(ctx context.Context, sockPath string, cfg Config) (*Client, error) {
	conn, err := (&net.Dialer{Timeout: 2 * time.Second}).DialContext(ctx, "unix", sockPath)
	if err != nil {
		return nil, err
	}
	c := &Client{cfg: cfg, conn: conn, lines: make(chan []byte), quit: make(chan struct{})}
	go c.readStdout()
	// Allow enough time for a degraded daemon to retry offline GLiNER loading
	// without stalling warm clients for the full 180s cold StartupTimeout.
	line, err := c.readLine(ctx, min(cfg.StartupTimeout, 15*time.Second), "ready line")
	if err == nil {
		c.capabilities, err = parseReadyLine(line)
	}
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		_ = c.Close()
		return nil, err
	}
	return c, nil
}

var errDaemonUnavailable = errors.New("the sidecar daemon is unavailable")

func connectDaemon(ctx context.Context, cfg Config) (*Client, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	sockPath, lockPath, err := daemonSocketPaths(cfg)
	if err == nil {
		c, err := dialOrStartDaemon(ctx, sockPath, lockPath, cfg)
		if !errors.Is(err, errDaemonUnavailable) {
			return c, err
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return Start(ctx, cfg)
}

// A successful dial with a slow handshake may just mean the serial daemon is
// busy serving another client. Never unlink a socket on a handshake error.
func staleDaemonSocket(err error) bool {
	return errors.Is(err, syscall.ENOENT) || errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, syscall.ENOTSOCK)
}

func dialOrStartDaemon(ctx context.Context, sockPath, lockPath string, cfg Config) (*Client, error) {
	if c, err := dialDaemon(ctx, sockPath, cfg); err == nil {
		return c, nil
	} else if !staleDaemonSocket(err) {
		return nil, errDaemonUnavailable
	}

	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0o600)
	if err != nil {
		return nil, errDaemonUnavailable
	}
	defer func() { _ = lock.Close() }() // Closing the descriptor releases flock.
	if fi, err := lock.Stat(); err != nil || !fi.Mode().IsRegular() {
		return nil, errDaemonUnavailable
	}
	if err := lockDaemon(ctx, lock); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errDaemonUnavailable
	}

	if c, err := dialDaemon(ctx, sockPath, cfg); err == nil {
		return c, nil
	} else if !staleDaemonSocket(err) {
		return nil, errDaemonUnavailable
	}
	if err := os.Remove(sockPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, errDaemonUnavailable
	}
	if err := startDaemon(ctx, sockPath, cfg); err != nil {
		return nil, err
	}
	c, err := dialDaemon(ctx, sockPath, cfg)
	if staleDaemonSocket(err) {
		retryCtx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
		defer cancel()
		ticker := time.NewTicker(daemonPollDelay)
		defer ticker.Stop()
		for staleDaemonSocket(err) && retryCtx.Err() == nil {
			select {
			case <-retryCtx.Done():
			case <-ticker.C:
				c, err = dialDaemon(retryCtx, sockPath, cfg)
			}
		}
	}
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errDaemonUnavailable
	}
	return c, nil
}

func lockDaemon(ctx context.Context, lock *os.File) error {
	fd := int(lock.Fd())
	ticker := time.NewTicker(daemonPollDelay)
	defer ticker.Stop()
	for ctx.Err() == nil {
		err := syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB)
		switch {
		case err == nil:
			return ctx.Err()
		case errors.Is(err, syscall.EINTR):
			continue
		case errors.Is(err, syscall.EWOULDBLOCK):
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-ticker.C:
			}
		default:
			return err
		}
	}
	return ctx.Err()
}

func startDaemon(ctx context.Context, sockPath string, cfg Config) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	args, err := scriptArgs(cfg)
	if err != nil {
		return err
	}
	stdoutR, stdoutW, err := os.Pipe()
	if err != nil {
		return fmt.Errorf("open daemon stdout: %w", err)
	}
	defer func() { _ = stdoutR.Close() }()
	stderrR, stderrW, err := os.Pipe()
	if err != nil {
		_ = stdoutW.Close()
		return fmt.Errorf("open daemon stderr: %w", err)
	}

	idle := strconv.FormatFloat(cfg.IdleTimeout.Seconds(), 'f', -1, 64)
	cmd := exec.Command(cfg.Python, append(args, "--serve-unix", sockPath, "--idle-timeout", idle)...)
	cmd.Env = childEnv(cfg)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Stdout = stdoutW
	cmd.Stderr = stderrW
	startErr := cmd.Start()
	_ = stdoutW.Close()
	_ = stderrW.Close()
	if startErr != nil {
		_ = stderrR.Close()
		return fmt.Errorf("start %s: %w", cfg.Python, startErr)
	}

	stderr := &tail{limit: stderrTailLimit}
	stderrDone := make(chan struct{})
	go func() {
		defer close(stderrDone)
		_, _ = io.Copy(stderr, stderrR)
	}()
	defer func() {
		_ = stderrR.Close()
		<-stderrDone
	}()

	// With real file descriptors os/exec has no copy goroutines. The reaper
	// cannot block on the pipes and reaps even after a successful daemon launch.
	exited := make(chan struct{})
	var waitErr error
	go func() {
		waitErr = cmd.Wait()
		close(exited)
		// Let the reader consume a final ready:false line, but don't wait for
		// EOF indefinitely if a grandchild inherited the pipe.
		_ = stdoutR.SetReadDeadline(time.Now().Add(daemonDrainGrace))
	}()
	defer func() {
		if err != nil {
			_ = killGroup(cmd)
			<-exited
		}
	}()

	startupCtx, cancel := context.WithTimeout(ctx, cfg.StartupTimeout)
	defer cancel()
	stop := context.AfterFunc(startupCtx, func() { _ = stdoutR.Close() })
	defer stop()
	line, readErr := bufio.NewReader(stdoutR).ReadBytes('\n')
	if err := ctx.Err(); err != nil {
		return err
	}
	if startupCtx.Err() != nil {
		return fmt.Errorf("the sidecar did not start: no ready line within %s", cfg.StartupTimeout)
	}
	if readErr != nil {
		_ = stderrR.SetReadDeadline(time.Now().Add(daemonDrainGrace))
		<-stderrDone
		if errors.Is(readErr, io.EOF) {
			// EOF may arrive before Wait publishes the child's exit status.
			timer := time.NewTimer(exitGrace)
			defer timer.Stop()
			select {
			case <-exited:
			case <-startupCtx.Done():
			case <-timer.C:
			}
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		select {
		case <-exited:
			if waitErr != nil {
				readErr = waitErr
			}
		default:
		}
		if text := reasonText(stderr.String()); text != "" {
			return fmt.Errorf("the sidecar did not start: %w; stderr: %s", readErr, text)
		}
		return fmt.Errorf("the sidecar did not start: %w", readErr)
	}
	_, err = parseReadyLine(line)
	var notReady *notReadyError
	if errors.As(err, &notReady) && notReady.socketError {
		return errDaemonUnavailable
	}
	return err
}
