package commands

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func fakeInstall(t *testing.T) installation {
	t.Helper()
	root := t.TempDir()
	exe := filepath.Join(root, "bin", appName)
	configDir := filepath.Join(root, "config", appName)
	for _, p := range []string{exe, filepath.Join(configDir, "options.json")} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return installation{[]string{exe}, configDir, removeFiles}
}

func exists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

func TestUninstall(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		stdin   string
		code    int
		removed bool
	}{
		{"confirmed", nil, "y\n", 0, true},
		{"confirmed in full", nil, "YES\r\n", 0, true},
		{"declined", nil, "n\n", 1, false},
		{"default is no", nil, "\n", 1, false},
		{"closed stdin", nil, "", 1, false},
		{"yes flag", []string{"-yes"}, "", 0, true},
		{"help", []string{"-h"}, "y\n", 0, false},
		{"unknown flag", []string{"-nope"}, "y\n", 2, false},
		{"extra argument", []string{"now"}, "y\n", 2, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := fakeInstall(t)
			var out, errOut bytes.Buffer
			if got := uninstall(c.args, strings.NewReader(c.stdin), &out, &errOut, in); got != c.code {
				t.Errorf("exit code = %d, want %d; stderr: %s", got, c.code, errOut.String())
			}
			for _, p := range []string{in.binaries[0], in.configDir} {
				if exists(p) == c.removed {
					t.Errorf("%s exists = %v, want %v", p, !c.removed, !c.removed)
				}
			}
		})
	}
}

func TestUninstallWithoutConfig(t *testing.T) {
	in := fakeInstall(t)
	if err := os.RemoveAll(in.configDir); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if got := uninstall([]string{"-yes"}, strings.NewReader(""), &out, &errOut, in); got != 0 {
		t.Errorf("exit code = %d; stderr: %s", got, errOut.String())
	}
	if strings.Contains(out.String(), in.configDir) {
		t.Errorf("output lists a missing config directory: %s", out.String())
	}
}

func TestUninstallKeepsConfigWhenBinaryRemovalFails(t *testing.T) {
	in := fakeInstall(t)
	in.remove = func([]string) error { return errors.New("permission denied") }
	var out, errOut bytes.Buffer
	if got := uninstall([]string{"-yes"}, strings.NewReader(""), &out, &errOut, in); got != 1 {
		t.Errorf("exit code = %d, want 1", got)
	}
	if !strings.Contains(errOut.String(), "permission denied") {
		t.Errorf("stderr does not report the failure: %q", errOut.String())
	}
	if !exists(in.configDir) {
		t.Error("config was removed after a failed uninstall")
	}
}

func TestBinaryPathsFollowsSymlink(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "target")
	link := filepath.Join(dir, "link")
	if err := os.WriteFile(target, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	for exe, want := range map[string][]string{target: {target}, link: {target, link}} {
		got, err := binaryPaths(exe)
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("binaryPaths(%q) = %v, %v; want %v", exe, got, err, want)
		}
	}
}

func TestIsDedicatedDir(t *testing.T) {
	root := t.TempDir()
	cases := []struct {
		dir   string
		files []string
		want  bool
	}{
		{filepath.Join("a", appName), []string{"app.exe"}, true},
		{filepath.Join("b", appName), []string{"app.exe", "README.md"}, false},
		{filepath.Join("c", "tools"), []string{"app.exe"}, false},
	}
	for _, c := range cases {
		dir := filepath.Join(root, c.dir)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, f := range c.files {
			if err := os.WriteFile(filepath.Join(dir, f), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if got := isDedicatedDir(filepath.Join(dir, "app.exe")); got != c.want {
			t.Errorf("isDedicatedDir(%s with %v) = %v, want %v", c.dir, c.files, got, c.want)
		}
	}
}

func TestPrintableEscapesTerminalControls(t *testing.T) {
	cases := map[string]string{
		`C:\Users\Zoë\it's here`: `C:\Users\Zoë\it's here`,
		"a\x1b[2K\rb\nc":         `a\x1b[2K\rb\nc`,
		"a\u202eb\u009b31m":      `a\u202eb\u009b31m`,
		"a\x9b31m":               "a\ufffd31m",
	}
	for in, want := range cases {
		if got := printable(in); got != want {
			t.Errorf("printable(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestUninstallEscapesPathsAndErrors(t *testing.T) {
	in := fakeInstall(t)
	in.binaries = []string{"bin\x1b[2K\rfake"}
	in.remove = func(b []string) error { return errors.New("remove " + b[0]) }
	var out, errOut bytes.Buffer
	if got := uninstall([]string{"-yes"}, strings.NewReader(""), &out, &errOut, in); got != 1 {
		t.Errorf("exit code = %d, want 1", got)
	}
	if s := out.String() + errOut.String(); strings.ContainsAny(s, "\x1b\r") {
		t.Errorf("output contains raw control characters: %q", s)
	}
}

func TestPowershellKeepsValuesOutOfTheScript(t *testing.T) {
	root := t.TempDir()
	t.Setenv("SystemRoot", root)
	exe := `C:\x'; calc; $(calc) "\app.exe`
	cmd, err := powershell(deleteAfterExitScript, exe, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(cmd.Path, root) {
		t.Errorf("PowerShell path %q is outside SystemRoot", cmd.Path)
	}
	if strings.Contains(strings.Join(cmd.Args, " "), "calc") {
		t.Errorf("path leaked into the command line: %q", cmd.Args)
	}
	if !slices.Contains(cmd.Env, "WOWHEAD_TUI_UNINSTALL_EXE="+exe) {
		t.Error("path was not passed through the environment")
	}
	t.Setenv("SystemRoot", "relative")
	if _, err := powershell(deleteAfterExitScript, exe, ""); err == nil {
		t.Error("relative SystemRoot was accepted")
	}
}
