package commands

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"wowhead-tui/internal/ui"
)

const appName = "wowhead-tui"

const removeFromPathScript = `$ErrorActionPreference = 'Stop'
$parts = @([Environment]::GetEnvironmentVariable('Path', 'User') -split ';' | Where-Object { $_ })
$keep = @($parts | Where-Object { $_.TrimEnd('\') -ne $env:WOWHEAD_TUI_UNINSTALL_DIR })
if ($keep.Count -ne $parts.Count) { [Environment]::SetEnvironmentVariable('Path', ($keep -join ';'), 'User') }`

const deleteAfterExitScript = `for ($i = 0; $i -lt 50; $i++) {
    try { Remove-Item -LiteralPath $env:WOWHEAD_TUI_UNINSTALL_EXE -Force -ErrorAction Stop; break }
    catch { Start-Sleep -Milliseconds 200 }
}
if ($env:WOWHEAD_TUI_UNINSTALL_DIR) { [IO.Directory]::Delete($env:WOWHEAD_TUI_UNINSTALL_DIR) }`

type installation struct {
	binaries  []string
	configDir string
	remove    func(binaries []string) error
}

func Uninstall(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintln(stderr, "error: could not locate the executable:", err)
		return 1
	}
	binaries, err := binaryPaths(exe)
	if err != nil {
		fmt.Fprintln(stderr, "error: could not resolve the executable:", err)
		return 1
	}
	configDir, err := ui.ConfigDir()
	if err != nil {
		configDir = ""
	}
	remove := removeFiles
	if runtime.GOOS == "windows" {
		remove = removeWindows
	}
	return uninstall(args, stdin, stdout, stderr, installation{binaries, configDir, remove})
}

func uninstall(args []string, stdin io.Reader, stdout, stderr io.Writer, in installation) int {
	fs := flag.NewFlagSet("uninstall", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "Usage: %s uninstall [-yes]\n\nRemoves %s and its saved options.\n\n", appName, appName)
		fs.PrintDefaults()
	}
	yes := fs.Bool("yes", false, "skip the confirmation prompt")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "error: unexpected argument %q\n", fs.Arg(0))
		return 2
	}

	hasConfig := false
	if in.configDir != "" {
		_, err := os.Stat(in.configDir)
		hasConfig = err == nil
	}

	fmt.Fprintln(stdout, "This will remove:")
	for _, p := range in.binaries {
		fmt.Fprintln(stdout, "  "+p)
	}
	if hasConfig {
		fmt.Fprintln(stdout, "  "+in.configDir)
	}
	if !*yes && !confirm(stdin, stdout) {
		fmt.Fprintln(stdout, "Uninstall cancelled.")
		return 1
	}

	if err := in.remove(in.binaries); err != nil {
		fmt.Fprintln(stderr, "error: could not uninstall:", err)
		return 1
	}
	if hasConfig {
		if err := os.RemoveAll(in.configDir); err != nil {
			fmt.Fprintln(stderr, "error: could not remove saved options:", err)
			return 1
		}
	}
	fmt.Fprintln(stdout, appName, "has been uninstalled.")
	return 0
}

func confirm(stdin io.Reader, stdout io.Writer) bool {
	fmt.Fprint(stdout, "Continue? [y/N] ")
	answer, err := bufio.NewReader(stdin).ReadString('\n')
	if err != nil {
		fmt.Fprintln(stdout)
	}
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes":
		return true
	}
	return false
}

func binaryPaths(exe string) ([]string, error) {
	info, err := os.Lstat(exe)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return []string{exe}, nil
	}
	target, err := filepath.EvalSymlinks(exe)
	if err != nil {
		return nil, err
	}
	return []string{target, exe}, nil
}

func removeFiles(paths []string) error {
	for _, p := range paths {
		if err := os.Remove(p); err != nil {
			return err
		}
	}
	return nil
}

func removeWindows(binaries []string) error {
	exe := binaries[0]
	if err := removeFiles(binaries[1:]); err != nil {
		return err
	}
	dir := ""
	if isDedicatedDir(exe) {
		dir = filepath.Dir(exe)
		if out, err := powershell(removeFromPathScript, exe, dir).CombinedOutput(); err != nil {
			return fmt.Errorf("updating PATH: %w: %s", err, strings.TrimSpace(string(out)))
		}
	}
	cleanup := powershell(deleteAfterExitScript, exe, dir)
	if err := cleanup.Start(); err != nil {
		return fmt.Errorf("scheduling removal of %s: %w", exe, err)
	}
	return cleanup.Process.Release()
}

func powershell(script, exe, dir string) *exec.Cmd {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.Dir = os.TempDir()
	cmd.Env = append(os.Environ(), "WOWHEAD_TUI_UNINSTALL_EXE="+exe, "WOWHEAD_TUI_UNINSTALL_DIR="+dir)
	return cmd
}

func isDedicatedDir(exe string) bool {
	dir := filepath.Dir(exe)
	if !strings.EqualFold(filepath.Base(dir), appName) {
		return false
	}
	entries, err := os.ReadDir(dir)
	return err == nil && len(entries) == 1
}
