package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// readText reads a file in text mode: CRLF becomes LF.
func readText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

func runCLI(argv ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(argv, &out, &errb)
	return code, out.String(), errb.String()
}

// TestGolden compares the port with the outputs of the original on the same inputs.
func TestGolden(t *testing.T) {
	g := func(p string) string { return filepath.Join("golden", filepath.FromSlash(p)) }
	cases := []struct {
		want string
		code int
		args []string
	}{
		{"clean/diff.json", 0, []string{"diff", g("clean/line_v1.L5X"), g("clean/line_v1_reformatted.L5X"), "--format", "json"}},
		{"clean/diff.txt", 0, []string{"diff", g("clean/line_v1.L5X"), g("clean/line_v1_reformatted.L5X")}},
		{"clean/summary.txt", 0, []string{"summary", g("clean/line_v1.L5X"), g("clean/line_v1_reformatted.L5X")}},
		{"planted/diff.json", 1, []string{"diff", g("planted/line_v1.L5X"), g("planted/line_v2.L5X"), "--format", "json"}},
		{"planted/diff.txt", 1, []string{"diff", g("planted/line_v1.L5X"), g("planted/line_v2.L5X")}},
		{"planted/diff.md", 1, []string{"diff", g("planted/line_v1.L5X"), g("planted/line_v2.L5X"), "--format", "md"}},
		{"planted/summary.json", 1, []string{"summary", g("planted/line_v1.L5X"), g("planted/line_v2.L5X"), "--format", "json"}},
		{"planted/summary.txt", 1, []string{"summary", g("planted/line_v1.L5X"), g("planted/line_v2.L5X")}},
		{"filtered/diff.json", 1, []string{"diff", "--only", "rung,line", "--ignore-comments", "--format", "json", g("filtered/line_v1.L5X"), g("filtered/line_v2.L5X")}},
		{"filtered/diff.txt", 1, []string{"diff", "--ignore-descriptions", g("filtered/line_v1.L5X"), g("filtered/line_v2.L5X"), "--only", "tag,program,routine"}},
		{"edge/diff.json", 1, []string{"diff", g("edge/edge_old.L5X"), g("edge/edge_new.L5X"), "--format", "json"}},
		{"edge/diff.txt", 1, []string{"diff", g("edge/edge_old.L5X"), g("edge/edge_new.L5X")}},
		{"edge/diff.md", 1, []string{"diff", g("edge/edge_old.L5X"), g("edge/edge_new.L5X"), "--format", "md"}},
		{"edge/summary.json", 1, []string{"summary", g("edge/edge_old.L5X"), g("edge/edge_new.L5X"), "--format", "json"}},
		{"edge/summary.txt", 1, []string{"summary", g("edge/edge_old.L5X"), g("edge/edge_new.L5X")}},
		{"codes/codes.txt", 0, []string{"codes"}},
	}
	for _, tc := range cases {
		t.Run(tc.want, func(t *testing.T) {
			code, out, errText := runCLI(tc.args...)
			if code != tc.code {
				t.Fatalf("exit %d, want %d (stderr %q)", code, tc.code, errText)
			}
			if want := readText(t, g(tc.want)); out != want {
				t.Errorf("output differs from %s\n--- got ---\n%s\n--- want ---\n%s", tc.want, out, want)
			}
		})
	}
}

func TestOutFileEqualsGolden(t *testing.T) {
	path := filepath.Join(t.TempDir(), "CHANGES.md")
	code, out, _ := runCLI("diff", "--format", "md", "--out", path,
		filepath.Join("golden", "planted", "line_v1.L5X"), filepath.Join("golden", "planted", "line_v2.L5X"))
	if code != 1 || out != "" {
		t.Fatalf("exit %d, stdout %q; want 1 and no stdout", code, out)
	}
	if got, want := readText(t, path), readText(t, filepath.Join("golden", "planted", "diff.md")); got != want {
		t.Error("the --out file differs from golden/planted/diff.md")
	}
}

// TestInputErrors checks the documented exit codes for bad input and bad options.
func TestInputErrors(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	v1 := filepath.Join("samples", "line_v1.L5X")
	empty := write("empty.L5X", "")
	badNumber := write("bad_number.L5X", `<RSLogix5000Content TargetType="Controller"><Controller Name="C">`+
		`<Programs><Program Name="P"><Routines><Routine Name="R" Type="RLL"><RLLContent>`+
		`<Rung Number="x"><Text>NOP();</Text></Rung></RLLContent></Routine></Routines></Program></Programs>`+
		`</Controller></RSLogix5000Content>`)
	partial := write("partial.L5X", `<RSLogix5000Content TargetType="Program"><Controller Name="C"/></RSLogix5000Content>`)
	wrongRoot := write("root.L5X", `<OtherRoot TargetType="Controller"><Controller Name="C"/></OtherRoot>`)
	utf16 := write("utf16.L5X", "<\x00R\x00/\x00>\x00")
	junk := write("junk.L5X", `<RSLogix5000Content TargetType="Controller"><Controller Name="C"/></RSLogix5000Content><x/>`)

	cases := []struct {
		name    string
		args    []string
		code    int
		errPart string
	}{
		{"missing file", []string{"diff", v1, filepath.Join(dir, "no_such_file.L5X")}, 2, "cannot read file"},
		{"empty file", []string{"diff", empty, v1}, 2, "D090"},
		{"DTD refused", []string{"diff", v1, filepath.Join("samples", "bad_dtd.L5X")}, 2, "DTD or entity declaration refused"},
		{"bad rung number", []string{"diff", v1, badNumber}, 2, "bad Number 'x' in Rung"},
		{"partial export", []string{"summary", partial, v1}, 2, "TargetType is 'Program', not 'Controller'"},
		{"wrong root", []string{"diff", v1, wrongRoot}, 2, "root element is OtherRoot"},
		{"not UTF-8", []string{"diff", v1, utf16}, 2, "only UTF-8 files are read"},
		{"junk after root", []string{"diff", v1, junk}, 2, "bad XML"},
		{"unknown --only kind", []string{"diff", v1, v1, "--only", "rung,nonsense,bogus"}, 2, "unknown kind in --only: bogus,nonsense"},
		{"bad --format", []string{"diff", v1, v1, "--format", "html"}, 2, "invalid choice"},
		{"md not for summary", []string{"summary", v1, v1, "--format", "md"}, 2, "invalid choice"},
		{"unknown option", []string{"diff", v1, v1, "--fast"}, 2, "unrecognized arguments"},
		{"one file only", []string{"diff", v1}, 2, "required"},
		{"no command", nil, 2, "required"},
		{"unknown command", []string{"merge", v1, v1}, 2, "invalid choice"},
		{"same file", []string{"diff", v1, v1}, 0, ""},
		{"empty --only keeps all", []string{"diff", v1, v1, "--only", " , "}, 0, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, out, errText := runCLI(tc.args...)
			if code != tc.code {
				t.Fatalf("exit %d, want %d (stderr %q)", code, tc.code, errText)
			}
			if !strings.Contains(errText, tc.errPart) {
				t.Errorf("stderr %q does not contain %q", errText, tc.errPart)
			}
			if code == 2 && out != "" {
				t.Errorf("exit 2 must give no report, got %q", out)
			}
		})
	}
}

func TestDemo(t *testing.T) {
	code, out, errText := runCLI("demo")
	if code != 0 {
		t.Fatalf("demo exit %d, stderr %q", code, errText)
	}
	for _, want := range []string{
		"changes: 0 (added 0, removed 0, changed 0, moved 0)",
		"changes: 19 (added 5, removed 3, changed 10, moved 1)",
		"D022 rung     MainProgram/MainRoutine rung 4 -> 5   text changed  +Aux_Run -Motor_Run",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("demo output has no line %q", want)
		}
	}
}

func TestHelpExitsZero(t *testing.T) {
	if code, out, _ := runCLI("--help"); code != 0 || !strings.Contains(out, "usage:") {
		t.Errorf("--help: exit %d, output %q", code, out)
	}
}
