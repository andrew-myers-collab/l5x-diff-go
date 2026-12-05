package l5x

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// MaxBytes is the largest file that ReadFile accepts.
var MaxBytes int64 = 50 * 1024 * 1024

var (
	limits          = []string{"HH", "H", "L", "LL"}
	controllerAttrs = []string{"ProcessorType", "MajorRev", "MinorRev"}
	dtdRe           = regexp.MustCompile(`(?i)<![\t\n\v\f\r ]*(DOCTYPE|ENTITY)`)
)

// Error means the file is not readable as an L5X controller export (code D090).
type Error struct{ Msg string }

func (e *Error) Error() string { return e.Msg }

func fail(format string, a ...any) error { return &Error{fmt.Sprintf(format, a...)} }

// ReadFile returns the project and the SHA-256 hex of the file bytes.
func ReadFile(path string) (*Project, string, error) {
	name := filepath.Base(path)
	info, err := os.Stat(path)
	if err == nil && info.Size() > MaxBytes {
		return nil, "", fail("%s: file is over 50 MB", name)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		var pe *os.PathError
		if errors.As(err, &pe) {
			err = pe.Err
		}
		return nil, "", fail("%s: cannot read file (%v)", name, err)
	}
	return ParseFile(data, name)
}

// ParseFile parses bytes that came from a file called name.
func ParseFile(data []byte, name string) (*Project, string, error) {
	p, err := Parse(data, name)
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(data)
	return p, hex.EncodeToString(sum[:]), nil
}

// repr quotes a value the way the original prints a missing or present attribute.
func repr(v string, ok bool) string {
	if !ok {
		return "None"
	}
	return "'" + v + "'"
}

// Parse reads L5X bytes. It refuses DTDs, entities, and input that is not UTF-8.
func Parse(data []byte, name string) (*Project, error) {
	if bytes.IndexByte(data, 0) >= 0 {
		return nil, fail("%s: only UTF-8 files are read", name)
	}
	if dtdRe.Match(data) {
		return nil, fail("%s: DTD or entity declaration refused", name)
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	if !utf8.Valid(data) {
		return nil, fail("%s: bad XML (not valid UTF-8)", name)
	}
	root, err := parseTree(data)
	if err != nil {
		return nil, fail("%s: bad XML (%v)", name, err)
	}
	if root.tag != "RSLogix5000Content" {
		return nil, fail("%s: root element is %s, not RSLogix5000Content", name, root.tag)
	}
	if t, ok := root.get("TargetType"); t != "Controller" {
		return nil, fail("%s: TargetType is %s, not 'Controller'", name, repr(t, ok))
	}
	ctl := root.find("Controller")
	if ctl == nil {
		return nil, fail("%s: no Controller element", name)
	}

	p := &Project{
		Controller: ctl.attr("Name"),
		Attrs:      map[string]string{"SoftwareRevision": root.attr("SoftwareRevision")},
		DataTypes:  names(ctl, "DataTypes/DataType"),
		AOIs:       names(ctl, "AddOnInstructionDefinitions/AddOnInstructionDefinition"),
		Tags:       tags(ctl, ""),
		Programs:   map[string]*Program{},
	}
	for _, a := range controllerAttrs {
		p.Attrs[a] = ctl.attr(a)
	}
	for _, pe := range ctl.findAll("Programs/Program") {
		prog := &Program{Name: pe.attr("Name"), Description: childText(pe, "Description"), Routines: map[string]*Routine{}}
		prog.Tags = tags(pe, prog.Name)
		for _, re := range pe.findAll("Routines/Routine") {
			rt, err := routine(re, name)
			if err != nil {
				return nil, err
			}
			prog.Routines[strings.ToLower(rt.Name)] = rt
		}
		p.Programs[strings.ToLower(prog.Name)] = prog
	}
	return p, nil
}

func childText(e *element, path string) string {
	if c := e.find(path); c != nil {
		return Norm(c.allText())
	}
	return ""
}

func names(e *element, path string) map[string]string {
	out := map[string]string{}
	for _, x := range e.findAll(path) {
		out[strings.ToLower(x.attr("Name"))] = x.attr("Name")
	}
	return out
}

func tags(e *element, scope string) map[string]*Tag {
	out := map[string]*Tag{}
	for _, t := range e.findAll("Tags/Tag") {
		tag := &Tag{
			Name: t.attr("Name"), Scope: scope, TagType: t.attr("TagType"), DataType: t.attr("DataType"),
			AliasFor: t.attr("AliasFor"), ExternalAccess: t.attr("ExternalAccess"),
			Description: childText(t, "Description"),
		}
		if dt := strings.ToUpper(tag.DataType); dt == "ALARM_DIGITAL" || dt == "ALARM_ANALOG" {
			tag.Alarm = alarm(t, dt)
		}
		out[strings.ToLower(tag.Name)] = tag
	}
	return out
}

func alarm(e *element, kind string) *Alarm {
	a := &Alarm{Kind: kind, Messages: map[string]string{}, Enabled: map[string]bool{}}
	for _, data := range e.findAll("Data") {
		if data.attr("Format") != "Alarm" {
			continue
		}
		data.iter("AlarmAnalogParameters", func(p *element) {
			for _, lim := range limits {
				if strings.ToLower(p.attr(lim+"Enabled")) == "true" {
					a.Enabled[lim] = true
				}
			}
		})
		for _, m := range data.findAll("AlarmConfig/Messages/Message") {
			a.Messages[m.attr("Type")] = childText(m, "Text")
		}
	}
	return a
}

func number(e *element, name string) (int, error) {
	v, ok := e.get("Number")
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return 0, fail("%s: bad Number %s in %s", name, repr(v, ok), e.tag)
	}
	return n, nil
}

func routine(e *element, name string) (*Routine, error) {
	rt := &Routine{Name: e.attr("Name"), Type: e.attr("Type"), Description: childText(e, "Description")}
	switch strings.ToUpper(rt.Type) {
	case "RLL":
		for _, x := range e.findAll("RLLContent/Rung") {
			n, err := number(x, name)
			if err != nil {
				return nil, err
			}
			rt.Rungs = append(rt.Rungs, Item{n, childText(x, "Comment"), childText(x, "Text")})
		}
	case "ST":
		for _, x := range e.findAll("STContent/Line") {
			n, err := number(x, name)
			if err != nil {
				return nil, err
			}
			rt.Lines = append(rt.Lines, Item{Number: n, Text: Norm(x.allText())})
		}
	default:
		for _, k := range e.kids {
			if strings.HasSuffix(k.tag, "Content") {
				rt.RawHash = contentHash(k)
				break
			}
		}
	}
	return rt, nil
}
