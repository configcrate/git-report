package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitOrSkip(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
}

func setupRepo(t *testing.T) string {
	t.Helper()
	gitOrSkip(t)
	dir := filepath.Join(t.TempDir(), "proj")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	run("init", "-b", "main")
	run("config", "user.email", "a@test.com")
	run("config", "user.name", "Alice")
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", ".")
	run("commit", "-m", "init")
	return dir
}

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestRunText(t *testing.T) {
	dir := setupRepo(t)
	code, stdout, stderr := runCLI(t, "--dir", dir)
	if code != 0 {
		t.Fatalf("exit = %d, stderr: %s", code, stderr)
	}
	if !strings.Contains(stdout, "commits:   1") || !strings.Contains(stdout, "Alice") {
		t.Errorf("text output wrong:\n%s", stdout)
	}
}

func TestRunHTMLFile(t *testing.T) {
	dir := setupRepo(t)
	out := filepath.Join(t.TempDir(), "r.html")
	code, _, stderr := runCLI(t, "--dir", dir, "--html", "-o", out)
	if code != 0 {
		t.Fatalf("exit = %d, stderr: %s", code, stderr)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "<!DOCTYPE html>") {
		t.Errorf("html report missing doctype: %s", data)
	}
}

func TestRunMD(t *testing.T) {
	dir := setupRepo(t)
	code, stdout, _ := runCLI(t, "--dir", dir, "--md")
	if code != 0 {
		t.Fatalf("exit = %d", code)
	}
	if !strings.Contains(stdout, "| 提交数 | 1 |") {
		t.Errorf("md output wrong:\n%s", stdout)
	}
}

func TestRunNotARepo(t *testing.T) {
	gitOrSkip(t)
	code, _, stderr := runCLI(t, "--dir", t.TempDir())
	if code != 1 {
		t.Errorf("expected exit 1, got %d", code)
	}
	if !strings.Contains(stderr, "error:") {
		t.Errorf("expected error, got: %s", stderr)
	}
}

func TestRunVersionAndUsage(t *testing.T) {
	if code, stdout, _ := runCLI(t, "--version"); code != 0 || strings.TrimSpace(stdout) == "" {
		t.Errorf("version: code=%d out=%q", code, stdout)
	}
	// No args defaults to the current directory; the test cwd is not a git
	// repo, so it must fail cleanly with an error (not panic).
	code, _, stderr := runCLI(t)
	if code == 0 {
		t.Errorf("expected failure outside a repo, got code 0")
	}
	if !strings.Contains(stderr, "error:") {
		t.Errorf("expected error message, got: %s", stderr)
	}
}
