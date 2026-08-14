package report

import (
	"strings"
	"testing"

	"github.com/configcrate/git-report/internal/stats"
)

func sampleReport() *stats.Report {
	return &stats.Report{
		RepoPath:     "/tmp/proj",
		TotalCommits: 10,
		TotalAuthors: 2,
		FirstDate:    "2026-01-01",
		LastDate:     "2026-08-01",
		TotalAdded:   500,
		TotalDeleted: 100,
		Authors: []stats.Author{
			{Name: "Alice", Commits: 7, Added: 400, Deleted: 80},
			{Name: "Bob", Commits: 3, Added: 100, Deleted: 20},
		},
		Months: []stats.Month{
			{Month: "2026-01", Commits: 2, Added: 50},
			{Month: "2026-08", Commits: 8, Added: 450},
		},
		Types: []stats.Type{
			{Ext: "go", Added: 400, Deleted: 80},
			{Ext: "md", Added: 100, Deleted: 20},
		},
	}
}

func TestText(t *testing.T) {
	out := Text(sampleReport())
	for _, want := range []string{"commits:   10", "authors:   2", "Alice", "+500", "2026-08"} {
		if !strings.Contains(out, want) {
			t.Errorf("Text missing %q:\n%s", want, out)
		}
	}
}

func TestMarkdown(t *testing.T) {
	out := Markdown(sampleReport())
	for _, want := range []string{"| 提交数 | 10 |", "| Alice | 7 |", "## git-report", "2026-08: 8 commits"} {
		if !strings.Contains(out, want) {
			t.Errorf("Markdown missing %q:\n%s", want, out)
		}
	}
}

func TestHTML(t *testing.T) {
	out := string(HTML(sampleReport()))
	for _, want := range []string{"<!DOCTYPE html>", "git-report", "commits 提交", "Alice", "月度趋势", "configcrate.com", "</html>"} {
		if !strings.Contains(out, want) {
			t.Errorf("HTML missing %q", want)
		}
	}
}

func TestEsc(t *testing.T) {
	if got := esc(`<a>&"`); got != "&lt;a&gt;&amp;&quot;" {
		t.Errorf("esc = %q", got)
	}
}
