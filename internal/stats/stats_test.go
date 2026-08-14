package stats

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func gitOrSkip(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
}

// setupRepo creates a git repository with deterministic history:
// two authors, three commits, two file types.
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

	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	commit := func(msg string) {
		t.Helper()
		run("add", ".")
		run("commit", "-m", msg)
	}

	write("main.go", "package main\n\nfunc main() {}\n")
	commit("init go")
	write("README.md", "# proj\n")
	commit("add readme")
	// Second author's commit.
	run("config", "user.name", "Bob")
	run("config", "user.email", "b@test.com")
	write("main.go", "package main\n\nfunc main() { println(\"hi\") }\n")
	commit("bob edit")
	return dir
}

func TestCollect(t *testing.T) {
	dir := setupRepo(t)
	r, err := Collect(context.Background(), dir)
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}

	if r.TotalCommits != 3 {
		t.Errorf("TotalCommits = %d, want 3", r.TotalCommits)
	}
	if r.TotalAuthors != 2 {
		t.Errorf("TotalAuthors = %d, want 2", r.TotalAuthors)
	}
	if r.TotalAdded == 0 {
		t.Error("TotalAdded should be > 0")
	}

	// Authors sorted by commits desc: Alice 2, Bob 1.
	if len(r.Authors) != 2 {
		t.Fatalf("Authors = %+v", r.Authors)
	}
	if r.Authors[0].Name != "Alice" || r.Authors[0].Commits != 2 {
		t.Errorf("top author wrong: %+v", r.Authors[0])
	}
	if r.Authors[1].Name != "Bob" || r.Authors[1].Commits != 1 {
		t.Errorf("second author wrong: %+v", r.Authors[1])
	}

	// File types must include go and md.
	exts := map[string]bool{}
	for _, ty := range r.Types {
		exts[ty.Ext] = true
	}
	if !exts["go"] || !exts["md"] {
		t.Errorf("types missing go/md: %v", exts)
	}

	// Month aggregation.
	if len(r.Months) != 1 {
		t.Errorf("Months = %+v", r.Months)
	} else if r.Months[0].Commits != 3 {
		t.Errorf("month commits = %d, want 3", r.Months[0].Commits)
	}
}

func TestCollectNotARepo(t *testing.T) {
	gitOrSkip(t)
	if _, err := Collect(context.Background(), t.TempDir()); err == nil {
		t.Error("Collect outside a repo should error")
	}
}

func TestParseLog(t *testing.T) {
	out := `COMMIT|abc123|Alice|2026-08-01T10:00:00+08:00
10	2	main.go
3	1	README.md

COMMIT|def456|Bob|2026-08-02T11:00:00+08:00
-	-	binary.bin
5	0	main.go

`
	commits, err := parseLog(out)
	if err != nil {
		t.Fatalf("parseLog: %v", err)
	}
	if len(commits) != 2 {
		t.Fatalf("commits = %d, want 2", len(commits))
	}
	c0 := commits[0]
	if c0.author != "Alice" || c0.added != 13 || c0.deleted != 3 {
		t.Errorf("commit 0 wrong: %+v", c0)
	}
	if len(c0.files) != 2 {
		t.Errorf("commit 0 files = %d, want 2", len(c0.files))
	}
	// Binary file ("-\t-") must be skipped.
	c1 := commits[1]
	if c1.added != 5 || c1.deleted != 0 {
		t.Errorf("commit 1 wrong: %+v", c1)
	}
	if len(c1.files) != 1 {
		t.Errorf("binary file should be skipped, files = %+v", c1.files)
	}
}

func TestExtOf(t *testing.T) {
	cases := []struct{ in, want string }{
		{"main.go", "go"},
		{"src/util/helper.go", "go"},
		{"README.md", "md"},
		{"Makefile", "other"},
		{"archive.tar.gz", "gz"}, // last segment is a valid short ext
		{"UPPER.C", "c"},
	}
	for _, c := range cases {
		if got := extOf(c.in); got != c.want {
			t.Errorf("extOf(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

var _ = time.Now
