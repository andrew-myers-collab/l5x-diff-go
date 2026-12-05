package l5x

import (
	"reflect"
	"testing"
)

func rungs(texts ...string) []Item {
	out := make([]Item, len(texts))
	for i, t := range texts {
		out[i] = Item{Number: i, Text: t}
	}
	return out
}

type rec struct {
	code         string
	oldNo, newNo int
}

func records(old, new []Item) []rec {
	out := []rec{}
	for _, c := range DiffItems("rung", "P/R", old, new, "P", "R") {
		out = append(out, rec{c.Code, c.OldNo, c.NewNo})
	}
	return out
}

func TestAlignRungs(t *testing.T) {
	abcd := rungs("XIC(A)OTE(B);", "XIC(C)OTE(D);", "XIC(E)OTE(F);", "XIC(G)OTE(H);")
	cases := []struct {
		name     string
		old, new []Item
		want     []rec
	}{
		{"equal lists", abcd, abcd, []rec{}},
		{"insert in middle gives one record", abcd,
			rungs("XIC(A)OTE(B);", "GRT(Level,50)OTE(High);", "XIC(C)OTE(D);", "XIC(E)OTE(F);", "XIC(G)OTE(H);"),
			[]rec{{"D020", -1, 1}}},
		{"delete", rungs("XIC(A)OTE(B);", "XIC(C)OTE(D);", "XIC(E)OTE(F);"), rungs("XIC(A)OTE(B);", "XIC(E)OTE(F);"),
			[]rec{{"D021", 1, -1}}},
		{"replace pair at or above ratio", rungs("XIC(A)OTE(B);", "XIC(Guard_OK)OTE(Motor_Run);"),
			rungs("XIC(A)OTE(B);", "XIC(Guard_OK)OTE(Aux_Run);"), []rec{{"D022", 1, 1}}},
		{"replace pair below ratio", rungs("XIC(A)OTE(B);", "XIC(Guard_OK)OTE(Motor_Run);"),
			rungs("XIC(A)OTE(B);", "MOV(99,Count);"), []rec{{"D021", 1, -1}, {"D020", -1, 1}}},
		{"uneven replace block", rungs("NOP();", "XIC(Guard_OK)OTE(Motor_Run);", "MOV(1,X);", "MOV(2,Y);", "XIC(Z)OTE(Q);"),
			rungs("NOP();", "XIC(Guard_OK)OTE(Aux_Run);", "XIC(Z)OTE(Q);"),
			[]rec{{"D022", 1, 1}, {"D021", 2, -1}, {"D021", 3, -1}}},
		{"move", abcd, rungs("XIC(A)OTE(B);", "XIC(E)OTE(F);", "XIC(G)OTE(H);", "XIC(C)OTE(D);"), []rec{{"D024", 1, 3}}},
		{"two equal rungs moved in order", rungs("NOP();", "NOP();", "XIC(A)OTE(B);", "XIC(C)OTE(D);", "XIC(E)OTE(F);"),
			rungs("XIC(A)OTE(B);", "XIC(C)OTE(D);", "XIC(E)OTE(F);", "NOP();", "NOP();"),
			[]rec{{"D024", 0, 3}, {"D024", 1, 4}}},
		{"whitespace only change", rungs("XIC(A) OTE(B);", "XIC(C)OTE(D);"), rungs("  XIC(A)    OTE(B);\n", "XIC(C)OTE(D);"), []rec{}},
		{"empty to one", nil, rungs("XIC(A)OTE(B);"), []rec{{"D020", -1, 0}}},
		{"one to empty", rungs("XIC(A)OTE(B);"), nil, []rec{{"D021", 0, -1}}},
		{"both empty", nil, nil, []rec{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := records(tc.old, tc.new); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSTLineCodes(t *testing.T) {
	old := []Item{{0, "", "A := 1;"}, {1, "", "B := 2;"}}
	new := []Item{{0, "", "A := 10;"}, {1, "", "B := 2;"}, {2, "", "C := 3;"}}
	got := DiffItems("line", "P/S", old, new, "P", "S")
	if len(got) != 2 || got[0].Code != "D027" || got[1].Code != "D025" {
		t.Fatalf("got %+v", got)
	}
	if got[0].Detail != `"A := 1;" -> "A := 10;"` || got[0].Path != "P/S line 0 -> 0" {
		t.Errorf("D027 record %+v", got[0])
	}
	if removed := DiffItems("line", "P/S", new, old, "P", "S"); len(removed) != 2 || removed[1].Code != "D026" {
		t.Errorf("D026 not given: %+v", removed)
	}
}

// TestRatio checks values that Python difflib gives for the same strings.
func TestRatio(t *testing.T) {
	cases := []struct {
		a, b string
		want float64
	}{
		{"abcd", "bcde", 0.75},
		{"", "", 1.0},
		{"abc", "", 0.0},
		{"XIC(Guard_OK)OTE(Motor_Run);", "XIC(Guard_OK)OTE(Aux_Run);", 2.0 * 23 / 54},
	}
	for _, tc := range cases {
		if got := ratio(tc.a, tc.b); got != tc.want {
			t.Errorf("ratio(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestOpcodes(t *testing.T) {
	// Python: SequenceMatcher(None, "qabxcd", "abycdf").get_opcodes()
	got := newMatcher([]rune("qabxcd"), []rune("abycdf"), false).opcodes()
	want := []opcode{{"delete", 0, 1, 0, 0}, {"equal", 1, 3, 0, 2}, {"replace", 3, 4, 2, 3}, {"equal", 4, 6, 3, 5}, {"insert", 6, 6, 5, 6}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
