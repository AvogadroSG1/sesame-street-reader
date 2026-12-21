package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecarsetup"
	"github.com/AvogadroSG1/sesame-street-reader/internal/syntaxsidecar"
	sidecarenv "github.com/AvogadroSG1/sesame-street-reader/sidecar"
)

// sidecarRoot is the directory a packaged build keeps its sidecar in. It is
// empty in a plain build and set with -ldflags -X by a package such as the
// Homebrew formula. Windows builds never set it, and Windows ignores it: the
// Sidecar there always lives in the user root.
var sidecarRoot = ""

// lookPath and runSidecarTool are replaced in tests.
var (
	lookPath       = exec.LookPath
	runSidecarTool = execSidecarTool
)

var sidecarCmd = newSidecarCommand()

func init() {
	rootCmd.AddCommand(sidecarCmd)
}

// newSidecarCommand builds a fresh sidecar command with its install subcommand.
func newSidecarCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "sidecar",
		Short: "Manage the Python sidecar",
		Long: `Manage the Python sidecar that gives cogload its syntax and entity metrics.

The sidecar is a Python environment with spaCy and GLiNER and their pinned
models. The other cogload metrics and every analyze metric work without it.`,
	}
	command.AddCommand(newSidecarInstallCommand())
	return command
}

func newSidecarInstallCommand() *cobra.Command {
	var dir string
	command := &cobra.Command{
		Use:   "install",
		Short: "Install the Python sidecar and its pinned models",
		Long: `Install the Python sidecar environment and download its pinned models.

The command needs uv on PATH and network access. It downloads several GB. It
writes the locked uv project into <dir>/sidecar, builds the environment in
<dir>/sidecar/.venv and caches the pinned models. It is safe to run again.

Without --dir the directory is the one this build was packaged with, and
otherwise <data dir>/sesame-street-reader, where the data dir is $XDG_DATA_HOME
when set to an absolute path and ~/.local/share otherwise.

On Windows the data dir falls back to %LOCALAPPDATA% instead, a uv\uv.exe
beside the executable is used before uv on PATH, uv always uses its managed
Python, and the uv cache (UV_CACHE_DIR) and the models (SESAME_MODEL_CACHE)
default to <dir>\uv-cache and <dir>\models.`,
		Example: `  sesame-street-reader sidecar install
  sesame-street-reader sidecar install --dir /opt/sesame`,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != 0 {
				return newUsageError("sidecar install takes no arguments, got %d", len(args))
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, span := tracer().Start(commandContext(cmd), "sidecar.install")
			defer span.End()
			if err := runSidecarInstall(ctx, cmd.OutOrStdout(), cmd.ErrOrStderr(), dir); err != nil {
				return failed(span, withSmartAppControlHint(sidecarGOOS, err, smartAppControlState))
			}
			return nil
		},
	}
	command.Flags().StringVar(&dir, "dir", "", "directory to install the sidecar into")
	command.SetFlagErrorFunc(usageFlagError)
	return command
}

// installerLockWait is how long an install waits out a momentary probe of the
// install lock before it decides another install holds it.
const installerLockWait = 3 * time.Second

// The stages an install reports to the shared install state.
const (
	stageSync   = "syncing the environment"
	stageModels = "downloading models"
)

// runSidecarInstall provisions the sidecar under the resolved root with this
// build's OS rules. It is the only code path that downloads the environment or
// the models. It claims the root first, so an install the MCP server started
// and a manual one never run together, and it records its stage and outcome in
// the install state the MCP server reads.
func runSidecarInstall(ctx context.Context, stdout, stderr io.Writer, dir string) error {
	root, err := sidecarInstallRootFor(sidecarGOOS, dir)
	if err != nil {
		return err
	}
	run, err := sidecarsetup.BeginWithin(root, installerLockWait)
	if errors.Is(err, sidecarsetup.ErrBusy) {
		return fmt.Errorf("another sidecar install is already running for %s: wait for it to finish, then run this command again if the sidecar is still missing", root)
	}
	if errors.Is(err, sidecarsetup.ErrWorkersStarting) {
		return fmt.Errorf("a sidecar worker is still loading its models for %s: close the servers using it or wait a minute, then run this command again", root)
	}
	if errors.Is(err, sidecarsetup.ErrNoLocking) {
		// A platform without file locks has nothing to coordinate with.
		return runSidecarInstallStaged(ctx, sidecarGOOS, stdout, stderr, dir, func(string) {})
	}
	if err != nil {
		// Fail closed: an installer that cannot take the lock, publish its state or
		// pass the worker barrier must not run uncoordinated.
		return fmt.Errorf("cannot coordinate the install for %s: %w", root, err)
	}
	err = runSidecarInstallStaged(ctx, sidecarGOOS, stdout, stderr, dir, run.Stage)
	// A successful install that cannot publish its revision is a failed setup.
	if publishErr := run.Complete(err); err == nil {
		err = publishErr
	}
	return err
}

// runSidecarInstallFor provisions the sidecar with goos's rules for the root,
// the uv lookup, the uv environment and the venv layout.
func runSidecarInstallFor(ctx context.Context, goos string, stdout, stderr io.Writer, dir string) error {
	return runSidecarInstallStaged(ctx, goos, stdout, stderr, dir, func(string) {})
}

// runSidecarInstallStaged is runSidecarInstallFor that reports each stage.
func runSidecarInstallStaged(ctx context.Context, goos string, stdout, stderr io.Writer, dir string, stage func(string)) error {
	root, err := sidecarInstallRootFor(goos, dir)
	if err != nil {
		return err
	}
	uv, err := findUVFor(goos)
	if err != nil {
		return errors.New("uv is not on PATH: install it (https://docs.astral.sh/uv/) and run this command again")
	}
	project := filepath.Join(root, "sidecar")
	if err := writeSidecarProject(project); err != nil {
		return err
	}
	env := append(os.Environ(), sidecarInstallEnvFor(goos, os.Getenv, root, sidecarRoot)...)
	stage(stageSync)
	if err := runSidecarTool(ctx, env, stderr, uv, "sync", "--locked", "--no-dev", "--project", project); err != nil {
		return fmt.Errorf("install the sidecar environment: %w", err)
	}
	python := syntaxsidecar.InstalledPythonFor(goos, root)
	if python == "" {
		return fmt.Errorf("uv did not create the sidecar Python at %s", syntaxsidecar.VenvPythonFor(goos, filepath.Join(project, ".venv")))
	}
	stage(stageModels)
	if err := runSidecarTool(ctx, env, stderr, python, filepath.Join(project, sidecarenv.PrefetchScript)); err != nil {
		return fmt.Errorf("download the pinned models: %w", err)
	}
	_, err = fmt.Fprintf(stdout, "Installed sidecar: %s\n", python)
	return err
}

// sidecarInstallRoot returns the absolute directory to install into: dir when
// given, else the packaged root, else the user-level root.
func sidecarInstallRoot(dir string) (string, error) {
	return sidecarInstallRootFor(sidecarGOOS, dir)
}

// sidecarInstallRootFor is sidecarInstallRoot with goos's rules.
func sidecarInstallRootFor(goos, dir string) (string, error) {
	if dir != "" {
		root, err := filepath.Abs(dir)
		if err != nil {
			return "", fmt.Errorf("resolve --dir: %w", err)
		}
		return root, nil
	}
	if packaged := syntaxsidecar.PackagedRootFor(goos, sidecarRoot); packaged != "" {
		return packaged, nil
	}
	if root := syntaxsidecar.UserRootFor(goos, os.Getenv, os.UserHomeDir); root != "" {
		return root, nil
	}
	return "", noSidecarRootErrorFor(goos)
}

// noSidecarRootErrorFor says which variable is missing when goos has no user
// Sidecar root.
func noSidecarRootErrorFor(goos string) error {
	if goos == goosWindows {
		return errors.New("LOCALAPPDATA is not set to an absolute path: pass --dir")
	}
	return errors.New("no home directory is set: pass --dir")
}

// writeSidecarProject writes the embedded uv project into project.
func writeSidecarProject(project string) error {
	if err := os.MkdirAll(project, 0o755); err != nil {
		return fmt.Errorf("create the sidecar directory: %w", err)
	}
	for _, name := range sidecarenv.Names {
		data, err := sidecarenv.Files.ReadFile(name)
		if err != nil {
			return fmt.Errorf("read embedded %s: %w", name, err)
		}
		if err := os.WriteFile(filepath.Join(project, name), data, 0o644); err != nil {
			return fmt.Errorf("write the sidecar project: %w", err)
		}
	}
	return nil
}

// execSidecarTool runs one provisioning tool. Its output goes to stderr so
// stdout keeps only the command's own result.
func execSidecarTool(ctx context.Context, env []string, stderr io.Writer, name string, args ...string) error {
	tool := exec.CommandContext(ctx, name, args...)
	tool.Env = env
	tool.Stdout = stderr
	tool.Stderr = stderr
	return tool.Run()
}
