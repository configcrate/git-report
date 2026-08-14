// Package stats parses git history and aggregates commit statistics:
// totals, per-author, per-month trends, and per-file-type lines.
package stats

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Author aggregates one author's contributions.
type Author struct {
	Name    string
	Commits int
	Added   int
	Deleted int
}

// Month aggregates activity in one calendar month.
type Month struct {
	Month   string // "2026-08"
	Commits int
	Added   int
	Deleted int
}

// Type aggregates line changes per file extension.
type Type struct {
	Ext     string // "go", "md", "other"
	Added   int
	Deleted int
}

// Report is the full statistical result.
type Report struct {
	RepoPath    string
	TotalCommits int
	TotalAuthors int
	FirstDate   string // "2006-01-02"
	LastDate    string
	TotalAdded  int
	TotalDeleted int
	Authors     []Author // sorted by commits desc
	Months      []Month  // chronological
	Types       []Type   // sorted by added desc
}

// Collect runs git log on the repository at dir and aggregates the result.
func Collect(ctx context.Context, dir string) (*Report, error) {
	out, err := runGit(ctx, dir, "log",
		"--numstat",
		"--pretty=format:COMMIT|%H|%an|%aI",
	)
	if err != nil {
		return nil, fmt.Errorf("git log failed (is %s a git repository?): %w", dir, err)
	}

	commits, err := parseLog(out)
	if err != nil {
		return nil, err
	}
	if len(commits) == 0 {
		return nil, fmt.Errorf("no commits found in %s", dir)
	}
	return aggregate(commits), nil
}

// runGit executes git and returns combined output.
func runGit(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("%s", msg)
	}
	return stdout.String(), nil
}

type commit struct {
	hash    string
	author  string
	date    time.Time
	added   int
	deleted int
	files   []fileStat
}

// fileStat records one file's line changes within a commit.
type fileStat struct {
	path    string
	added   int
	deleted int
}

// parseLog parses `git log --numstat --pretty=format:COMMIT|...` output.
func parseLog(out string) ([]commit, error) {
	var commits []commit
	var cur *commit
	scanner := bufio.NewScanner(strings.NewReader(out))
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, "COMMIT|"):
			parts := strings.Split(line, "|")
			if len(parts) != 4 {
				return nil, fmt.Errorf("malformed commit line: %q", line)
			}
			t, err := time.Parse(time.RFC3339, parts[3])
			if err != nil {
				return nil, fmt.Errorf("bad date %q: %w", parts[3], err)
			}
			commits = append(commits, commit{hash: parts[1], author: parts[2], date: t})
			cur = &commits[len(commits)-1]
		case line == "":
			cur = nil
		default:
			if cur == nil {
				continue
			}
			fields := strings.SplitN(line, "\t", 3)
			if len(fields) != 3 {
				continue
			}
			added, err1 := strconv.Atoi(strings.TrimSpace(fields[0]))
			deleted, err2 := strconv.Atoi(strings.TrimSpace(fields[1]))
			if err1 != nil || err2 != nil {
				continue // binary file ("-\t-")
			}
			cur.added += added
			cur.deleted += deleted
			cur.files = append(cur.files, fileStat{path: fields[2], added: added, deleted: deleted})
		}
	}
	return commits, scanner.Err()
}

func aggregate(commits []commit) *Report {
	r := &Report{
		TotalCommits: len(commits),
		FirstDate:    commits[len(commits)-1].date.Format("2006-01-02"),
		LastDate:     commits[0].date.Format("2006-01-02"),
	}

	authorMap := map[string]*Author{}
	monthMap := map[string]*Month{}
	typeMap := map[string]*Type{}

	for i := range commits {
		c := &commits[i]
		r.TotalAdded += c.added
		r.TotalDeleted += c.deleted

		a := authorMap[c.author]
		if a == nil {
			a = &Author{Name: c.author}
			authorMap[c.author] = a
		}
		a.Commits++
		a.Added += c.added
		a.Deleted += c.deleted

		mk := c.date.Format("2006-01")
		m := monthMap[mk]
		if m == nil {
			m = &Month{Month: mk}
			monthMap[mk] = m
		}
		m.Commits++
		m.Added += c.added
		m.Deleted += c.deleted

		for _, f := range c.files {
			ext := extOf(f.path)
			t := typeMap[ext]
			if t == nil {
				t = &Type{Ext: ext}
				typeMap[ext] = t
			}
			t.Added += f.added
			t.Deleted += f.deleted
		}
	}

	for _, a := range authorMap {
		r.Authors = append(r.Authors, *a)
	}
	sort.Slice(r.Authors, func(i, j int) bool {
		if r.Authors[i].Commits != r.Authors[j].Commits {
			return r.Authors[i].Commits > r.Authors[j].Commits
		}
		return r.Authors[i].Added > r.Authors[j].Added
	})
	r.TotalAuthors = len(r.Authors)

	for _, m := range monthMap {
		r.Months = append(r.Months, *m)
	}
	sort.Slice(r.Months, func(i, j int) bool { return r.Months[i].Month < r.Months[j].Month })

	for _, t := range typeMap {
		r.Types = append(r.Types, *t)
	}
	sort.Slice(r.Types, func(i, j int) bool { return r.Types[i].Added > r.Types[j].Added })

	return r
}

// extOf returns the lowercased file extension (or "other").
func extOf(path string) string {
	base := path
	if i := strings.LastIndex(base, "/"); i >= 0 {
		base = base[i+1:]
	}
	if i := strings.LastIndex(base, "."); i >= 0 && i < len(base)-1 {
		ext := strings.ToLower(base[i+1:])
		if len(ext) <= 8 {
			return ext
		}
	}
	return "other"
}
