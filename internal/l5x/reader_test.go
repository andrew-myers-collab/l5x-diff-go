package l5x

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func doc(body string) []byte {
	return []byte(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" +
		`<RSLogix5000Content SchemaRevision="1.0" SoftwareRevision="33.01" TargetType="Controller">` +
		`<Controller Name="DEMO_PLC9" ProcessorType="DEMO-CPU" MajorRev="33" MinorRev="1">` + body +
		`</Controller></RSLogix5000Content>`)
}

func mustParse(t *testing.T, body string) *Project {
	t.Helper()
	p, err := Parse(doc(body), "test.L5X")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestParseErrors(t *testing.T) {
	good := string(doc(""))
	cases := []struct{ name, data, want string }{
		{"wrong root", strings.ReplaceAll(good, "RSLogix5000Content", "OtherRoot"), "root element is OtherRoot"},
		{"partial export", strings.Replace(good, `TargetType="Controller"`, `TargetType="Program"`, 1), "TargetType is 'Program'"},
		{"no TargetType", strings.Replace(good, ` TargetType="Controller"`, "", 1), "TargetType is None"},
		{"not closed", "<RSLogix5000Content><not closed", "bad XML"},
		{"DTD", `<?xml version="1.0"?><!DOCTYPE x [<!ENTITY e "boom">]>` + strings.SplitN(good, "?>", 2)[1], "DTD"},
		{"no controller", `<RSLogix5000Content TargetType="Controller"/>`, "no Controller element"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte(tc.data), "x.L5X")
			var e *Error
			if !errors.As(err, &e) || !strings.Contains(e.Msg, tc.want) {
				t.Errorf("error %v, want one with %q", err, tc.want)
			}
		})
	}
}

func TestSizeCap(t *testing.T) {
	path := filepath.Join(t.TempDir(), "big.L5X")
	if err := os.WriteFile(path, doc(""), 0o644); err != nil {
		t.Fatal(err)
	}
	saved := MaxBytes
	MaxBytes = 10
	_, _, err := ReadFile(path)
	MaxBytes = saved
	if err == nil || !strings.Contains(err.Error(), "50 MB") {
		t.Errorf("error %v, want the 50 MB message", err)
	}
	if p, _, err := ReadFile(path); err != nil || p.Controller != "DEMO_PLC9" {
		t.Errorf("normal read failed: %v", err)
	}
}

func TestTagsInBothScopes(t *testing.T) {
	p := mustParse(t, `<Tags><Tag Name="Run" TagType="Base" DataType="BOOL" ExternalAccess="Read/Write">`+
		`<Description><![CDATA[ Run  bit ]]></Description></Tag></Tags>`+
		`<Programs><Program Name="P1"><Tags><Tag Name="Step" TagType="Alias" DataType="DINT" AliasFor="Run"/></Tags></Program></Programs>`)
	if d := p.Tags["run"].Description; d != "Run bit" {
		t.Errorf("description %q", d)
	}
	step := p.Programs["p1"].Tags["step"]
	if step.Scope != "P1" || step.TagType != "Alias" || step.AliasFor != "Run" {
		t.Errorf("step %+v", step)
	}
}

func TestAlarmMessagesAndEnables(t *testing.T) {
	p := mustParse(t, `<Tags><Tag Name="Alm" DataType="ALARM_ANALOG"><Data Format="Alarm">`+
		`<AlarmAnalogParameters HHEnabled="true" HEnabled="false" LEnabled="TRUE" LLEnabled="false"/>`+
		`<AlarmConfig><Messages><Message Type="HH"><Text Lang="en-US"><![CDATA[Very high]]></Text></Message>`+
		`<Message Type="L"><Text>Low</Text></Message></Messages></AlarmConfig></Data></Tag></Tags>`)
	a := p.Tags["alm"].Alarm
	if !reflect.DeepEqual(a.Enabled, map[string]bool{"HH": true, "L": true}) {
		t.Errorf("enabled %v", a.Enabled)
	}
	if !reflect.DeepEqual(a.Messages, map[string]string{"HH": "Very high", "L": "Low"}) {
		t.Errorf("messages %v", a.Messages)
	}
}

func TestRungCommentAndText(t *testing.T) {
	p := mustParse(t, `<Programs><Program Name="P"><Routines><Routine Name="R" Type="RLL"><RLLContent>`+
		`<Rung Number="4" Type="N"><Comment><![CDATA[Start the main motor]]></Comment>`+
		`<Text><![CDATA[XIC(Start_PB)OTE(Motor_Run);]]></Text></Rung>`+
		`<Rung Number="5"><Text>`+"\n  XIC(A)   OTE(B);\n"+`</Text></Rung>`+
		`</RLLContent></Routine></Routines></Program></Programs>`)
	want := []Item{{4, "Start the main motor", "XIC(Start_PB)OTE(Motor_Run);"}, {5, "", "XIC(A) OTE(B);"}}
	if got := p.Programs["p"].Routines["r"].Rungs; !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
}

func TestFBDHashStable(t *testing.T) {
	a := `<Programs><Program Name="P"><Routines><Routine Name="F" Type="FBD">` +
		`<FBDContent SheetSize="Letter"><Sheet Number="1"><IRef ID="0" X="1" Operand="A"/></Sheet>` +
		`</FBDContent></Routine></Routines></Program></Programs>`
	b := `<Programs><Program Name="P"><Routines><Routine Type="FBD" Name="F">` + "\n  " +
		`<FBDContent SheetSize="Letter">` + "\n    " + `<Sheet Number="1"><!-- note -->` + "\n      " +
		`<IRef Operand="A" X="1" ID="0"></IRef>` + "\n    </Sheet>\n  </FBDContent>\n</Routine></Routines></Program></Programs>"
	c := strings.Replace(a, `X="1"`, `X="2"`, 1)
	var h []string
	for _, body := range []string{a, b, c} {
		h = append(h, mustParse(t, body).Programs["p"].Routines["f"].RawHash)
	}
	if h[0] != h[1] || h[0] == h[2] || len(h[0]) != 64 {
		t.Errorf("hashes %v", h)
	}
}

// TestCanonicalForm checks the C14N 2.0 text that is hashed.
func TestCanonicalForm(t *testing.T) {
	root, err := parseTree([]byte(`<a z="1" b="x&quot;&#9;"><e/> t &amp; <![CDATA[<u>]]> <k xml:space="preserve"> s </k></a>`))
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	writeCanon(&b, root, false)
	want := `<a b="x&quot;&#x9;" z="1"><e></e>t &amp; &lt;u&gt;<k xml:space="preserve"> s </k></a>`
	if b.String() != want {
		t.Errorf("got  %s\nwant %s", b.String(), want)
	}
}

// TestAttributeWhitespace checks that literal whitespace in an attribute becomes a
// space, as in the original, and that text and character references do not change.
func TestAttributeWhitespace(t *testing.T) {
	root, err := parseTree([]byte("<a b=\"p\r\nq\tr\" c='&#10;'><!-- x\ty --><![CDATA[1\t2]]></a>"))
	if err != nil {
		t.Fatal(err)
	}
	if b, c := root.attr("b"), root.attr("c"); b != "p q r" || c != "\n" {
		t.Errorf("b %q, c %q", b, c)
	}
	if root.text != "1\t2" {
		t.Errorf("text %q", root.text)
	}
}
