package l5x

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Kinds are the values that --only accepts.
var Kinds = []string{"controller", "tag", "program", "routine", "rung", "line", "alarm", "datatype", "aoi"}

// Code is one row of the code table.
type Code struct{ ID, Kind, Text string }

// Codes is the code table in report order.
var Codes = []Code{
	{"D001", "tag", "tag added"},
	{"D002", "tag", "tag removed"},
	{"D003", "tag", "tag attribute changed (TagType, DataType, AliasFor, ExternalAccess)"},
	{"D004", "tag", "tag description changed"},
	{"D005", "tag", "tag name changed only in letter case"},
	{"D010", "program", "program added"},
	{"D011", "program", "program removed"},
	{"D012", "program", "program description changed"},
	{"D013", "routine", "routine added"},
	{"D014", "routine", "routine removed"},
	{"D015", "routine", "routine type changed (no rung compare)"},
	{"D016", "routine", "routine description changed"},
	{"D020", "rung", "rung added"},
	{"D021", "rung", "rung removed"},
	{"D022", "rung", "rung text changed (detail lists +added and -removed operands)"},
	{"D023", "rung", "rung comment changed"},
	{"D024", "rung", "rung (or ST line) moved: same text, new position"},
	{"D025", "line", "ST line added"},
	{"D026", "line", "ST line removed"},
	{"D027", "line", "ST line changed"},
	{"D028", "routine", "FBD or SFC content changed (canonical XML hash compare)"},
	{"D030", "alarm", "alarm message text changed (one record per message type)"},
	{"D031", "alarm", "alarm limit enable changed (one record per limit)"},
	{"D040", "datatype", "data type added or removed"},
	{"D041", "aoi", "add-on instruction added or removed"},
	{"D050", "controller", "controller attribute changed"},
	{"D090", "file", "file not readable as L5X (exit 2, no report)"},
}

// Options filter the change records.
type Options struct {
	IgnoreComments     bool            // drop D023
	IgnoreDescriptions bool            // drop D004, D012, D016
	Only               map[string]bool // keep only these kinds; empty keeps all
}

var (
	reportAttrs = []string{"SoftwareRevision", "ProcessorType", "MajorRev", "MinorRev"}
	rungCodes   = map[string]string{"add": "D020", "remove": "D021", "change": "D022", "move": "D024"}
	lineCodes   = map[string]string{"add": "D025", "remove": "D026", "change": "D027", "move": "D024"}
	opField     = map[string]string{"add": "added", "remove": "removed", "change": "text", "move": "moved"}
)

func quoted(a, b string) string { return `"` + a + `" -> "` + b + `"` }

// sortedKeys returns the union of the keys of two maps, sorted.
func sortedKeys[V any](a, b map[string]V) []string {
	seen := map[string]bool{}
	for k := range a {
		seen[k] = true
	}
	for k := range b {
		seen[k] = true
	}
	keys := make([]string, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Compare returns the sorted change records from project old to project new.
func Compare(old, new *Project, opt Options) []Change {
	var out []Change
	for _, name := range reportAttrs {
		a, b := old.Attrs[name], new.Attrs[name]
		if a != b {
			ctl := new.Controller
			if ctl == "" {
				ctl = old.Controller
			}
			out = append(out, Change{Code: "D050", Kind: "controller", Path: ctl, Field: name, Old: a, New: b, Detail: a + " -> " + b})
		}
	}
	out = append(out, diffNames("D040", "datatype", old.DataTypes, new.DataTypes)...)
	out = append(out, diffNames("D041", "aoi", old.AOIs, new.AOIs)...)
	out = append(out, diffTags(old.Tags, new.Tags, "")...)
	for _, key := range sortedKeys(old.Programs, new.Programs) {
		a, b := old.Programs[key], new.Programs[key]
		switch {
		case b == nil:
			out = append(out, Change{Code: "D011", Kind: "program", Path: a.Name, Field: "removed", Old: a.Name, Program: a.Name})
		case a == nil:
			out = append(out, Change{Code: "D010", Kind: "program", Path: b.Name, Field: "added", New: b.Name, Program: b.Name})
		default:
			if a.Description != b.Description {
				out = append(out, Change{Code: "D012", Kind: "program", Path: b.Name, Field: "description",
					Old: a.Description, New: b.Description, Detail: quoted(a.Description, b.Description), Program: b.Name})
			}
			out = append(out, diffTags(a.Tags, b.Tags, b.Name)...)
			out = append(out, diffRoutines(a, b)...)
		}
	}

	kept := []Change{}
	for _, c := range out {
		if opt.IgnoreComments && c.Code == "D023" {
			continue
		}
		if opt.IgnoreDescriptions && (c.Code == "D004" || c.Code == "D012" || c.Code == "D016") {
			continue
		}
		if len(opt.Only) > 0 && !opt.Only[c.Kind] {
			continue
		}
		kept = append(kept, c)
	}
	sort.SliceStable(kept, func(i, j int) bool { return less(kept[i], kept[j]) })
	return kept
}

// less orders by program (controller scope first), routine, code, old number,
// new number, path, and field.
func less(x, y Change) bool {
	if (x.Program != "") != (y.Program != "") {
		return x.Program == ""
	}
	for _, p := range [][2]string{
		{strings.ToLower(x.Program), strings.ToLower(y.Program)},
		{strings.ToLower(x.Routine), strings.ToLower(y.Routine)},
		{x.Code, y.Code},
	} {
		if p[0] != p[1] {
			return p[0] < p[1]
		}
	}
	if x.OldNo != y.OldNo {
		return x.OldNo < y.OldNo
	}
	if x.NewNo != y.NewNo {
		return x.NewNo < y.NewNo
	}
	if xp, yp := strings.ToLower(x.Path), strings.ToLower(y.Path); xp != yp {
		return xp < yp
	}
	return x.Field < y.Field
}

func diffNames(code, kind string, old, new map[string]string) []Change {
	var out []Change
	for _, key := range sortedKeys(old, new) {
		a, inOld := old[key]
		b, inNew := new[key]
		switch {
		case !inNew:
			out = append(out, Change{Code: code, Kind: kind, Path: a, Field: "removed", Old: a, OldNo: -1, NewNo: -1})
		case !inOld:
			out = append(out, Change{Code: code, Kind: kind, Path: b, Field: "added", New: b, OldNo: -1, NewNo: -1})
		}
	}
	return out
}

func orNone(s string) string {
	if s == "" {
		return "(none)"
	}
	return s
}

func diffTags(old, new map[string]*Tag, program string) []Change {
	var out []Change
	prefix := ""
	if program != "" {
		prefix = program + "/"
	}
	add := func(c Change) {
		c.Program, c.OldNo, c.NewNo = program, -1, -1
		out = append(out, c)
	}
	for _, key := range sortedKeys(old, new) {
		a, b := old[key], new[key]
		if a == nil {
			add(Change{Code: "D001", Kind: "tag", Path: prefix + b.Name, Field: "added", New: b.Name, Detail: b.DataType})
			continue
		}
		if b == nil {
			add(Change{Code: "D002", Kind: "tag", Path: prefix + a.Name, Field: "removed", Old: a.Name, Detail: a.DataType})
			continue
		}
		path := prefix + b.Name
		if a.Name != b.Name {
			add(Change{Code: "D005", Kind: "tag", Path: path, Field: "name", Old: a.Name, New: b.Name, Detail: a.Name + " -> " + b.Name})
		}
		for _, f := range [][3]string{
			{"TagType", a.TagType, b.TagType},
			{"DataType", a.DataType, b.DataType},
			{"AliasFor", a.AliasFor, b.AliasFor},
			{"ExternalAccess", a.ExternalAccess, b.ExternalAccess},
		} {
			if strings.ToLower(f[1]) != strings.ToLower(f[2]) {
				add(Change{Code: "D003", Kind: "tag", Path: path, Field: f[0], Old: f[1], New: f[2],
					Detail: orNone(f[1]) + " -> " + orNone(f[2])})
			}
		}
		if a.Description != b.Description {
			add(Change{Code: "D004", Kind: "tag", Path: path, Field: "description", Old: a.Description,
				New: b.Description, Detail: quoted(a.Description, b.Description)})
		}
		if a.Alarm != nil && b.Alarm != nil {
			for _, c := range diffAlarm(a.Alarm, b.Alarm, path) {
				add(c)
			}
		}
	}
	return out
}

func diffAlarm(a, b *Alarm, path string) []Change {
	var out []Change
	for _, t := range sortedKeys(a.Messages, b.Messages) {
		x, y := a.Messages[t], b.Messages[t]
		if x != y {
			out = append(out, Change{Code: "D030", Kind: "alarm", Path: path, Field: t, Old: x, New: y, Detail: quoted(x, y)})
		}
	}
	for _, lim := range limits {
		x, y := a.Enabled[lim], b.Enabled[lim]
		if x != y {
			xs, ys := strconv.FormatBool(x), strconv.FormatBool(y)
			out = append(out, Change{Code: "D031", Kind: "alarm", Path: path, Field: lim + "Enabled", Old: xs, New: ys, Detail: xs + " -> " + ys})
		}
	}
	return out
}

func diffRoutines(a, b *Program) []Change {
	var out []Change
	prog := b.Name
	for _, key := range sortedKeys(a.Routines, b.Routines) {
		x, y := a.Routines[key], b.Routines[key]
		where := func(c Change) Change {
			c.Program, c.OldNo, c.NewNo = prog, -1, -1
			if y != nil {
				c.Routine = y.Name
			} else {
				c.Routine = x.Name
			}
			return c
		}
		if y == nil {
			out = append(out, where(Change{Code: "D014", Kind: "routine", Path: prog + "/" + x.Name, Field: "removed", Old: x.Name, Detail: x.Type}))
			continue
		}
		if x == nil {
			out = append(out, where(Change{Code: "D013", Kind: "routine", Path: prog + "/" + y.Name, Field: "added", New: y.Name, Detail: y.Type}))
			continue
		}
		path := prog + "/" + y.Name
		if x.Description != y.Description {
			out = append(out, where(Change{Code: "D016", Kind: "routine", Path: path, Field: "description",
				Old: x.Description, New: y.Description, Detail: quoted(x.Description, y.Description)}))
		}
		if strings.ToLower(x.Type) != strings.ToLower(y.Type) {
			out = append(out, where(Change{Code: "D015", Kind: "routine", Path: path, Field: "type", Old: x.Type, New: y.Type, Detail: x.Type + " -> " + y.Type}))
			continue
		}
		switch strings.ToUpper(y.Type) {
		case "RLL":
			out = append(out, DiffItems("rung", path, x.Rungs, y.Rungs, prog, y.Name)...)
		case "ST":
			out = append(out, DiffItems("line", path, x.Lines, y.Lines, prog, y.Name)...)
		default:
			if x.RawHash != y.RawHash {
				out = append(out, where(Change{Code: "D028", Kind: "routine", Path: path, Field: "content", Old: x.RawHash, New: y.RawHash,
					Detail: fmt.Sprintf("%s sha256 %s -> %s", y.Type, head(x.RawHash, 12), head(y.RawHash, 12))}))
			}
		}
	}
	return out
}

func head(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func numText(it *Item) string {
	if it == nil {
		return "-"
	}
	return strconv.Itoa(it.Number)
}

func numOf(it *Item) int {
	if it == nil {
		return -1
	}
	return it.Number
}

func textOf(it *Item) string {
	if it == nil {
		return ""
	}
	return it.Text
}

// DiffItems gives the change records for the rungs (kind "rung") or ST lines
// (kind "line") of one routine.
func DiffItems(kind, path string, old, new []Item, program, routine string) []Change {
	codes := lineCodes
	if kind == "rung" {
		codes = rungCodes
	}
	var out []Change
	for _, s := range align(old, new) {
		base := Change{Kind: kind, Path: fmt.Sprintf("%s %s %s -> %s", path, kind, numText(s.old), numText(s.new)),
			Program: program, Routine: routine, OldNo: numOf(s.old), NewNo: numOf(s.new)}
		if code, ok := codes[s.op]; ok {
			c := base
			c.Code, c.Field, c.Old, c.New = code, opField[s.op], textOf(s.old), textOf(s.new)
			switch s.op {
			case "change":
				if kind == "rung" {
					c.Detail = OperandDetail(c.Old, c.New)
				} else {
					c.Detail = quoted(c.Old, c.New)
				}
			case "add", "remove":
				c.Detail = c.New
				if c.Detail == "" {
					c.Detail = c.Old
				}
			}
			out = append(out, c)
		}
		if kind == "rung" && (s.op == "equal" || s.op == "move") && s.old.Comment != s.new.Comment {
			c := base
			c.Code, c.Field, c.Old, c.New = "D023", "comment", s.old.Comment, s.new.Comment
			c.Detail = quoted(c.Old, c.New)
			out = append(out, c)
		}
	}
	return out
}
