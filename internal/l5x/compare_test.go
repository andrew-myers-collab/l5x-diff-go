package l5x

import (
	"reflect"
	"strings"
	"testing"
)

// sample builds a small project. Each call gives a new copy.
func sample() *Project {
	alarm := &Alarm{Kind: "ALARM_ANALOG", Messages: map[string]string{"H": "Level high", "LL": "Level low low"},
		Enabled: map[string]bool{"HH": true, "H": true}}
	main := &Routine{Name: "MainRoutine", Type: "RLL", Description: "Main logic",
		Rungs: []Item{{0, "Start", "XIC(Start_PB)OTE(Run);"}, {1, "", "XIC(Run)OTE(Lamp);"}}}
	calc := &Routine{Name: "Calc", Type: "ST", Lines: []Item{{0, "", "A := B;"}}}
	prog := &Program{Name: "MainProgram", Description: "Main program",
		Tags:     map[string]*Tag{"step": {Name: "Step", Scope: "MainProgram", TagType: "Base", DataType: "DINT", ExternalAccess: "Read/Write"}},
		Routines: map[string]*Routine{"mainroutine": main, "calc": calc}}
	return &Project{
		Controller: "DEMO_PLC9",
		Attrs:      map[string]string{"SoftwareRevision": "33.01", "ProcessorType": "DEMO-CPU", "MajorRev": "33", "MinorRev": "1"},
		DataTypes:  map[string]string{"udt_a": "UDT_A"},
		AOIs:       map[string]string{"aoi_a": "AOI_A"},
		Tags: map[string]*Tag{
			"start_pb": {Name: "Start_PB", TagType: "Base", DataType: "BOOL", ExternalAccess: "Read/Write", Description: "Start button"},
			"tank_alm": {Name: "Tank_Alm", TagType: "Base", DataType: "ALARM_ANALOG", ExternalAccess: "Read/Write", Alarm: alarm},
		},
		Programs: map[string]*Program{"mainprogram": prog},
	}
}

type key struct{ code, path, field string }

func TestRules(t *testing.T) {
	cases := []struct {
		name   string
		change func(old, new *Project)
		opt    Options
		want   []key
	}{
		{"no change", func(o, n *Project) {}, Options{}, nil},
		{"D001 tag added", func(o, n *Project) { n.Tags["aux_run"] = &Tag{Name: "Aux_Run", TagType: "Base", DataType: "BOOL"} },
			Options{}, []key{{"D001", "Aux_Run", "added"}}},
		{"D002 tag removed", func(o, n *Project) { delete(n.Programs["mainprogram"].Tags, "step") },
			Options{}, []key{{"D002", "MainProgram/Step", "removed"}}},
		{"D003 tag attribute changed", func(o, n *Project) {
			n.Tags["start_pb"].DataType = "DINT"
			n.Tags["start_pb"].ExternalAccess = "Read Only"
		}, Options{}, []key{{"D003", "Start_PB", "DataType"}, {"D003", "Start_PB", "ExternalAccess"}}},
		{"D003 not for letter case only", func(o, n *Project) {
			n.Tags["start_pb"].DataType = "bool"
			n.Programs["mainprogram"].Routines["mainroutine"].Type = "rll"
		}, Options{}, nil},
		{"D004 tag description", func(o, n *Project) { n.Tags["start_pb"].Description = "Green start button" },
			Options{}, []key{{"D004", "Start_PB", "description"}}},
		{"D004 dropped by --ignore-descriptions", func(o, n *Project) { n.Tags["start_pb"].Description = "Green" },
			Options{IgnoreDescriptions: true}, nil},
		{"D005 name case", func(o, n *Project) { n.Tags["start_pb"].Name = "START_PB" },
			Options{}, []key{{"D005", "START_PB", "name"}}},
		{"D010 program added", func(o, n *Project) {
			n.Programs["extra"] = &Program{Name: "Extra", Routines: map[string]*Routine{"r": {Name: "R", Type: "RLL", Rungs: rungs("NOP();")}}}
		}, Options{}, []key{{"D010", "Extra", "added"}}},
		{"D011 program removed", func(o, n *Project) { delete(n.Programs, "mainprogram") },
			Options{}, []key{{"D011", "MainProgram", "removed"}}},
		{"D012 program description", func(o, n *Project) { n.Programs["mainprogram"].Description = "New text" },
			Options{}, []key{{"D012", "MainProgram", "description"}}},
		{"D013 routine added", func(o, n *Project) {
			n.Programs["mainprogram"].Routines["diag"] = &Routine{Name: "Diag", Type: "RLL", Rungs: rungs("NOP();", "NOP();")}
		}, Options{}, []key{{"D013", "MainProgram/Diag", "added"}}},
		{"D014 routine removed", func(o, n *Project) { delete(n.Programs["mainprogram"].Routines, "calc") },
			Options{}, []key{{"D014", "MainProgram/Calc", "removed"}}},
		{"D015 routine type", func(o, n *Project) { n.Programs["mainprogram"].Routines["calc"].Type = "FBD" },
			Options{}, []key{{"D015", "MainProgram/Calc", "type"}}},
		{"D016 routine description", func(o, n *Project) { n.Programs["mainprogram"].Routines["mainroutine"].Description = "Other" },
			Options{}, []key{{"D016", "MainProgram/MainRoutine", "description"}}},
		{"D023 rung comment", func(o, n *Project) {
			n.Programs["mainprogram"].Routines["mainroutine"].Rungs[0].Comment = "Start  the line"
		},
			Options{}, []key{{"D023", "MainProgram/MainRoutine rung 0 -> 0", "comment"}}},
		{"D023 dropped by --ignore-comments", func(o, n *Project) { n.Programs["mainprogram"].Routines["mainroutine"].Rungs[0].Comment = "x" },
			Options{IgnoreComments: true}, nil},
		{"D028 FBD hash", func(o, n *Project) {
			o.Programs["mainprogram"].Routines["f"] = &Routine{Name: "F", Type: "FBD", RawHash: strings.Repeat("a", 64)}
			n.Programs["mainprogram"].Routines["f"] = &Routine{Name: "F", Type: "FBD", RawHash: strings.Repeat("b", 64)}
		}, Options{}, []key{{"D028", "MainProgram/F", "content"}}},
		{"D030 alarm message", func(o, n *Project) { n.Tags["tank_alm"].Alarm.Messages["H"] = "Level high, check valve" },
			Options{}, []key{{"D030", "Tank_Alm", "H"}}},
		{"D031 alarm limit enable", func(o, n *Project) { n.Tags["tank_alm"].Alarm.Enabled = map[string]bool{"HH": true, "LL": true} },
			Options{}, []key{{"D031", "Tank_Alm", "HEnabled"}, {"D031", "Tank_Alm", "LLEnabled"}}},
		{"D040 data type", func(o, n *Project) { n.DataTypes = map[string]string{"udt_b": "UDT_B"} },
			Options{}, []key{{"D040", "UDT_A", "removed"}, {"D040", "UDT_B", "added"}}},
		{"D041 add-on instruction", func(o, n *Project) { n.AOIs["aoi_b"] = "AOI_B" },
			Options{}, []key{{"D041", "AOI_B", "added"}}},
		{"D050 controller attribute", func(o, n *Project) { n.Attrs["SoftwareRevision"] = "34.01" },
			Options{}, []key{{"D050", "DEMO_PLC9", "SoftwareRevision"}}},
		{"--only keeps one kind", func(o, n *Project) {
			n.Attrs["SoftwareRevision"] = "34.01"
			n.Tags["start_pb"].Description = "Green"
		}, Options{Only: map[string]bool{"tag": true}}, []key{{"D004", "Start_PB", "description"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			old, new := sample(), sample()
			tc.change(old, new)
			var got []key
			for _, c := range Compare(old, new, tc.opt) {
				got = append(got, key{c.Code, c.Path, c.Field})
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestBucketsAndTotals(t *testing.T) {
	changes := []Change{{Code: "D001"}, {Code: "D040", Field: "removed"}, {Code: "D041", Field: "added"},
		{Code: "D024"}, {Code: "D022"}, {Code: "D026"}}
	want := "changes: 6 (added 2, removed 2, changed 1, moved 1)"
	if got := TotalsLine(changes); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestJSONIsASCII(t *testing.T) {
	info := FileInfo{File: "a.L5X"}
	out := RenderJSON(info, info, []Change{{Code: "D004", Kind: "tag", Path: "T", Old: "<a & b>", New: "en \u2013 dash \U0001F600 \x7f"}})
	for _, want := range []string{`"old": "<a & b>"`, `"new": "en \u2013 dash \ud83d\ude00 \u007f"`, `"counts": {` + "\n" + `    "D004": 1`} {
		if !strings.Contains(out, want) {
			t.Errorf("JSON has no %s:\n%s", want, out)
		}
	}
	if empty := RenderJSON(info, info, nil); !strings.Contains(empty, `"changes": [],`) || !strings.Contains(empty, `"counts": {},`) {
		t.Errorf("empty report:\n%s", empty)
	}
}
