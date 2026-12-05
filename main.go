// Command l5x-diff-go lists the real changes between two L5X controller exports.
//
//	l5x-diff-go diff OLD.L5X NEW.L5X [--format text|md|json] [--out FILE]
//	            [--ignore-comments] [--ignore-descriptions] [--only KINDS]
//	l5x-diff-go summary OLD.L5X NEW.L5X [--format text|json]
//	l5x-diff-go codes
//	l5x-diff-go demo
//
// Exit codes: 0 no change record, 1 one or more change records, 2 usage error or D090.
package main

import (
	"embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"example.com/l5x-diff-go/internal/l5x"
)

//go:embed samples/*.L5X
var samples embed.FS

const usage = `usage: l5x-diff-go {diff,summary,codes,demo} ...

  diff OLD NEW [--format text|md|json] [--out FILE] [--ignore-comments]
               [--ignore-descriptions] [--only KINDS]
  summary OLD NEW [--format text|json]
  codes
  demo
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// usageError prints the usage and the message, and gives exit code 2.
func usageError(stderr io.Writer, format string, a ...any) int {
	fmt.Fprint(stderr, usage)
	fmt.Fprintf(stderr, "l5x-diff-go: error: "+format+"\n", a...)
	return 2
}

type args struct {
	cmd, old, new, format, out, only   string
	ignoreComments, ignoreDescriptions bool
}

// parse reads the command line in the same way as the original (options can come
// before, between, or after the two file names).
func parse(argv []string) (args, string, bool) {
	a := args{format: "text"}
	if len(argv) == 0 {
		return a, "the following arguments are required: cmd", false
	}
	a.cmd = argv[0]
	valueFlags := map[string]bool{}
	boolFlags := map[string]*bool{}
	formats := []string{"text", "json"}
	switch a.cmd {
	case "diff":
		valueFlags = map[string]bool{"--format": true, "--out": true, "--only": true}
		boolFlags = map[string]*bool{"--ignore-comments": &a.ignoreComments, "--ignore-descriptions": &a.ignoreDescriptions}
		formats = []string{"text", "md", "json"}
	case "summary":
		valueFlags = map[string]bool{"--format": true}
	case "codes", "demo":
		if len(argv) > 1 {
			return a, "unrecognized arguments: " + strings.Join(argv[1:], " "), false
		}
		return a, "", true
	default:
		return a, fmt.Sprintf("argument cmd: invalid choice: '%s' (choose from diff, summary, codes, demo)", a.cmd), false
	}

	var pos []string
	rest := argv[1:]
	for i := 0; i < len(rest); i++ {
		arg := rest[i]
		if arg == "--" {
			pos = append(pos, rest[i+1:]...)
			break
		}
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			pos = append(pos, arg)
			continue
		}
		name, value, hasValue := strings.Cut(arg, "=")
		if p, ok := boolFlags[name]; ok && !hasValue {
			*p = true
			continue
		}
		if !valueFlags[name] {
			return a, "unrecognized arguments: " + arg, false
		}
		if !hasValue {
			if i+1 >= len(rest) {
				return a, "argument " + name + ": expected one argument", false
			}
			i++
			value = rest[i]
		}
		switch name {
		case "--format":
			ok := false
			for _, f := range formats {
				ok = ok || f == value
			}
			if !ok {
				return a, fmt.Sprintf("argument --format: invalid choice: '%s' (choose from %s)", value, strings.Join(formats, ", ")), false
			}
			a.format = value
		case "--out":
			a.out = value
		case "--only":
			a.only = value
		}
	}
	if len(pos) < 2 {
		return a, "the following arguments are required: old, new", false
	}
	if len(pos) > 2 {
		return a, "unrecognized arguments: " + strings.Join(pos[2:], " "), false
	}
	a.old, a.new = pos[0], pos[1]
	return a, "", true
}

// onlyKinds reads the --only list. It returns the unknown kinds, sorted.
func onlyKinds(s string) (map[string]bool, []string) {
	only := map[string]bool{}
	for _, k := range strings.Split(s, ",") {
		if k = strings.ToLower(strings.TrimSpace(k)); k != "" {
			only[k] = true
		}
	}
	known := map[string]bool{}
	for _, k := range l5x.Kinds {
		known[k] = true
	}
	var bad []string
	for k := range only {
		if !known[k] {
			bad = append(bad, k)
		}
	}
	sort.Strings(bad)
	return only, bad
}

func run(argv []string, stdout, stderr io.Writer) int {
	if len(argv) > 0 && (argv[0] == "-h" || argv[0] == "--help") {
		fmt.Fprint(stdout, usage)
		return 0
	}
	a, msg, ok := parse(argv)
	if !ok {
		return usageError(stderr, "%s", msg)
	}
	switch a.cmd {
	case "codes":
		fmt.Fprint(stdout, l5x.RenderCodes())
		return 0
	case "demo":
		return demo(stdout, stderr)
	}

	opt := l5x.Options{IgnoreComments: a.ignoreComments, IgnoreDescriptions: a.ignoreDescriptions}
	if a.only != "" {
		only, bad := onlyKinds(a.only)
		if len(bad) > 0 {
			return usageError(stderr, "unknown kind in --only: %s", strings.Join(bad, ","))
		}
		opt.Only = only
	}

	oldP, oldSHA, err := l5x.ReadFile(a.old)
	if err == nil {
		var newP *l5x.Project
		var newSHA string
		newP, newSHA, err = l5x.ReadFile(a.new)
		if err == nil {
			oldInfo := l5x.NewFileInfo(filepath.Base(a.old), oldSHA, oldP)
			newInfo := l5x.NewFileInfo(filepath.Base(a.new), newSHA, newP)
			return report(a, opt, oldP, newP, oldInfo, newInfo, stdout, stderr)
		}
	}
	fmt.Fprintf(stderr, "D090 file not readable as L5X: %v\n", err)
	return 2
}

func report(a args, opt l5x.Options, oldP, newP *l5x.Project, oldInfo, newInfo l5x.FileInfo, stdout, stderr io.Writer) int {
	var text string
	var changes []l5x.Change
	if a.cmd == "summary" {
		changes = l5x.Compare(oldP, newP, l5x.Options{})
		text = l5x.RenderSummary(oldInfo, newInfo, changes, a.format)
	} else {
		changes = l5x.Compare(oldP, newP, opt)
		render := map[string]func(l5x.FileInfo, l5x.FileInfo, []l5x.Change) string{
			"text": l5x.RenderText, "md": l5x.RenderMarkdown, "json": l5x.RenderJSON,
		}[a.format]
		text = render(oldInfo, newInfo, changes)
	}
	if a.out != "" {
		if err := os.WriteFile(a.out, []byte(text), 0o644); err != nil {
			fmt.Fprintf(stderr, "cannot write %s: %v\n", a.out, err)
			return 2
		}
	} else {
		fmt.Fprint(stdout, text)
	}
	if len(changes) > 0 {
		return 1
	}
	return 0
}

// demo compares the embedded synthetic samples, like the CI demo of the original.
func demo(stdout, stderr io.Writer) int {
	load := func(name string) (*l5x.Project, l5x.FileInfo, error) {
		data, err := samples.ReadFile("samples/" + name)
		if err != nil {
			return nil, l5x.FileInfo{}, err
		}
		p, sha, err := l5x.ParseFile(data, name)
		if err != nil {
			return nil, l5x.FileInfo{}, err
		}
		return p, l5x.NewFileInfo(name, sha, p), nil
	}
	v1, v1Info, err1 := load("line_v1.L5X")
	re, reInfo, err2 := load("line_v1_reformatted.L5X")
	v2, v2Info, err3 := load("line_v2.L5X")
	for _, err := range []error{err1, err2, err3} {
		if err != nil {
			fmt.Fprintf(stderr, "D090 file not readable as L5X: %v\n", err)
			return 2
		}
	}

	same := l5x.Compare(v1, re, l5x.Options{})
	fmt.Fprintln(stdout, "$ l5x-diff-go diff samples/line_v1.L5X samples/line_v1_reformatted.L5X")
	fmt.Fprint(stdout, l5x.RenderText(v1Info, reInfo, same))
	fmt.Fprintln(stdout)
	changes := l5x.Compare(v1, v2, l5x.Options{})
	fmt.Fprintln(stdout, "$ l5x-diff-go diff samples/line_v1.L5X samples/line_v2.L5X")
	fmt.Fprint(stdout, l5x.RenderText(v1Info, v2Info, changes))
	fmt.Fprintln(stdout)
	fmt.Fprintf(stdout, "demo: reformatted copy gives %d records (exit 0), v1 to v2 gives %d records (exit 1)\n",
		len(same), len(changes))
	if len(same) != 0 || len(changes) == 0 {
		return 1
	}
	return 0
}
