// Command git-report analyzes a git repository and prints statistics:
// totals, per-author contributions, monthly trends, and file types.
// Reports can be rendered as terminal text, markdown, or a dark HTML page.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/configcrate/git-report/internal/report"
	"github.com/configcrate/git-report/internal/stats"
)

// version is overridable at build time:
//
//	go build -ldflags "-X main.version=x.y.z"
var version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	// Flags may appear before or after the path.
	args = reorderFlags(args, "--o", "--dir")

	fs := flag.NewFlagSet("git-report", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		dir     = fs.String("dir", ".", "repository directory")
		outFile = fs.String("o", "", "output file (with --html or --md)")
		asHTML  = fs.Bool("html", false, "emit a dark-styled HTML report")
		asMD    = fs.Bool("md", false, "emit a markdown report")
		showVer = fs.Bool("version", false, "print version and exit")
	)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "git-report %s - git 代码统计与报告 / git commit statistics and reports\n\n", version)
		fmt.Fprintf(stderr, "用法 / Usage:\n")
		fmt.Fprintf(stderr, "  git-report                    # 当前仓库，终端摘要\n")
		fmt.Fprintf(stderr, "  git-report --dir ../project   # 指定仓库\n")
		fmt.Fprintf(stderr, "  git-report --html -o r.html   # 暗色 HTML 报告\n")
		fmt.Fprintf(stderr, "  git-report --md -o r.md       # Markdown 报告\n\n")
		fmt.Fprintf(stderr, "Flags / 参数:\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *showVer {
		fmt.Fprintln(stdout, version)
		return 0
	}

	abs, err := filepath.Abs(*dir)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	r, err := stats.Collect(context.Background(), abs)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	r.RepoPath = abs

	var content []byte
	switch {
	case *asHTML:
		content = report.HTML(r)
	case *asMD:
		content = []byte(report.Markdown(r))
	default:
		content = []byte(report.Text(r))
	}

	if *outFile != "" {
		if err := os.WriteFile(*outFile, content, 0o644); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		fmt.Fprintf(stderr, "written %s (%d bytes)\n", *outFile, len(content))
		return 0
	}
	stdout.Write(content)
	return 0
}

// reorderFlags moves flags (and their values) ahead of positional arguments.
func reorderFlags(args []string, valueFlags ...string) []string {
	val := map[string]bool{}
	for _, v := range valueFlags {
		val[v] = true
		if len(v) > 2 && v[:2] == "--" {
			val["-"+v[2:]] = true
		}
	}
	var flags, positional []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if len(a) > 0 && a[0] == '-' {
			flags = append(flags, a)
			if val[a] && i+1 < len(args) {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		positional = append(positional, a)
	}
	return append(flags, positional...)
}
