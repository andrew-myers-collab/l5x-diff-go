package l5x

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode/utf16"
)

// FileInfo describes one input file in a report. Fields are in JSON key order.
type FileInfo struct {
	Controller       string `json:"controller"`
	File             string `json:"file"`
	SHA256           string `json:"sha256"`
	SoftwareRevision string `json:"software_revision"`
}

// NewFileInfo makes the file block of a report.
func NewFileInfo(name, sha string, p *Project) FileInfo {
	return FileInfo{Controller: p.Controller, File: name, SHA256: sha, SoftwareRevision: p.Attrs["SoftwareRevision"]}
}

// bucket returns added, removed, moved, or changed for one record.
func bucket(c Change) string {
	switch c.Code {
	case "D001", "D010", "D013", "D020", "D025":
		return "added"
	case "D002", "D011", "D014", "D021", "D026":
		return "removed"
	case "D040", "D041":
		if c.Field == "added" || c.Field == "removed" {
			return c.Field
		}
	case "D024":
		return "moved"
	}
	return "changed"
}

// TotalsLine is the last line of the text report.
func TotalsLine(changes []Change) string {
	n := map[string]int{}
	for _, c := range changes {
		n[bucket(c)]++
	}
	return fmt.Sprintf("changes: %d (added %d, removed %d, changed %d, moved %d)",
		len(changes), n["added"], n["removed"], n["changed"], n["moved"])
}

func header(old, new FileInfo) []string {
	var lines []string
	for _, f := range []struct {
		label string
		info  FileInfo
	}{{"old", old}, {"new", new}} {
		lines = append(lines, fmt.Sprintf("%s: %s  sha256 %s  rev %s  controller %s",
			f.label, f.info.File, head(f.info.SHA256, 12), f.info.SoftwareRevision, f.info.Controller))
	}
	return append(lines, "old sha256: "+old.SHA256, "new sha256: "+new.SHA256)
}

// TextLine is one record of the text report.
func TextLine(c Change) string {
	what := c.Field + " changed"
	if c.Field == "added" || c.Field == "removed" || c.Field == "moved" {
		what = c.Field
	}
	line := fmt.Sprintf("%s %-8s %s   %s", c.Code, c.Kind, c.Path, what)
	if c.Detail != "" {
		line += "  " + c.Detail
	}
	return line
}

func group(c Change) string {
	switch {
	case c.Program == "":
		return "controller"
	case c.Routine != "":
		return c.Program + "/" + c.Routine
	}
	return c.Program
}

func joinLines(lines []string) string { return strings.Join(lines, "\n") + "\n" }

// RenderText is the default report: a header, one block per group, and the totals.
func RenderText(old, new FileInfo, changes []Change) string {
	lines := header(old, new)
	cur := "\x00"
	for _, c := range changes {
		if g := group(c); g != cur {
			cur = g
			lines = append(lines, "", "["+g+"]")
		}
		lines = append(lines, TextLine(c))
	}
	return joinLines(append(lines, "", TotalsLine(changes)))
}

// record is one change in the JSON report. Fields are in sorted key order.
type record struct {
	Code   string `json:"code"`
	Detail string `json:"detail"`
	Field  string `json:"field"`
	Kind   string `json:"kind"`
	New    string `json:"new"`
	Old    string `json:"old"`
	Path   string `json:"path"`
}

func countBy(changes []Change, key func(Change) string) map[string]int {
	m := map[string]int{}
	for _, c := range changes {
		m[key(c)]++
	}
	return m
}

// toJSON writes v with 2-space indent, sorted keys, and only ASCII characters.
func toJSON(v any) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		panic(err) // only plain strings, ints, and maps are encoded
	}
	var b strings.Builder
	for _, r := range buf.String() {
		switch {
		case r < 0x7f:
			b.WriteRune(r)
		case r > 0xffff:
			r1, r2 := utf16.EncodeRune(r)
			fmt.Fprintf(&b, `\u%04x\u%04x`, r1, r2)
		default:
			fmt.Fprintf(&b, `\u%04x`, r)
		}
	}
	return b.String()
}

// RenderJSON is the JSON report.
func RenderJSON(old, new FileInfo, changes []Change) string {
	recs := make([]record, 0, len(changes))
	for _, c := range changes {
		recs = append(recs, record{c.Code, c.Detail, c.Field, c.Kind, c.New, c.Old, c.Path})
	}
	return toJSON(struct {
		Changes []record       `json:"changes"`
		Counts  map[string]int `json:"counts"`
		New     FileInfo       `json:"new"`
		Old     FileInfo       `json:"old"`
	}{recs, countBy(changes, func(c Change) string { return c.Code }), new, old})
}

var mdCell = strings.NewReplacer(`\`, `\`, "|", `\|`, "\n", " ")

// RenderMarkdown is the change record report: a file table, then one table per program.
func RenderMarkdown(old, new FileInfo, changes []Change) string {
	lines := []string{"# L5X change report", "", "| | Old | New |", "|---|---|---|"}
	for _, r := range [][3]string{
		{"File", old.File, new.File},
		{"SHA-256", old.SHA256, new.SHA256},
		{"Controller", old.Controller, new.Controller},
		{"Software revision", old.SoftwareRevision, new.SoftwareRevision},
	} {
		lines = append(lines, fmt.Sprintf("| %s | %s | %s |", r[0], mdCell.Replace(r[1]), mdCell.Replace(r[2])))
	}
	lines = append(lines, "", TotalsLine(changes))
	for i, c := range changes {
		if i == 0 || c.Program != changes[i-1].Program {
			title := "Controller scope"
			if c.Program != "" {
				title = "Program " + c.Program
			}
			lines = append(lines, "", "## "+mdCell.Replace(title), "", "| Code | Object | Field | Old | New |", "|---|---|---|---|---|")
		}
		lines = append(lines, fmt.Sprintf("| %s | %s | %s | %s | %s |", c.Code,
			mdCell.Replace(c.Path), mdCell.Replace(c.Field), mdCell.Replace(c.Old), mdCell.Replace(c.New)))
	}
	lines = append(lines, "", "This report lists differences only. It does not replace a review.")
	return joinLines(lines)
}

func codeText(id string) string {
	for _, c := range Codes {
		if c.ID == id {
			return c.Text
		}
	}
	return ""
}

func sortedNames(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// RenderSummary gives counts per kind and per code, as text or JSON.
func RenderSummary(old, new FileInfo, changes []Change, format string) string {
	byKind := countBy(changes, func(c Change) string { return c.Kind })
	byCode := countBy(changes, func(c Change) string { return c.Code })
	if format == "json" {
		return toJSON(struct {
			Counts map[string]int `json:"counts"`
			Kinds  map[string]int `json:"kinds"`
			New    FileInfo       `json:"new"`
			Old    FileInfo       `json:"old"`
			Total  int            `json:"total"`
		}{byCode, byKind, new, old, len(changes)})
	}
	lines := append(header(old, new), "", "by kind:")
	for _, k := range sortedNames(byKind) {
		lines = append(lines, fmt.Sprintf("  %-10s %d", k, byKind[k]))
	}
	lines = append(lines, "", "by code:")
	for _, k := range sortedNames(byCode) {
		lines = append(lines, fmt.Sprintf("  %s  %3d  %s", k, byCode[k], codeText(k)))
	}
	return joinLines(append(lines, "", TotalsLine(changes)))
}

// RenderCodes is the code table.
func RenderCodes() string {
	var b strings.Builder
	for _, c := range Codes {
		fmt.Fprintf(&b, "%s  %-10s %s\n", c.ID, c.Kind, c.Text)
	}
	return b.String()
}
