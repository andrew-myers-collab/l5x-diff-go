package l5x

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"
)

const xmlURL = "http://www.w3.org/XML/1998/namespace"

// element is a small element tree in the style of ElementTree: text before the
// first child is in text, text after an element is in its tail.
type element struct {
	tag   string
	attrs []xml.Attr
	kids  []*element
	text  string
	tail  string
}

func qname(n xml.Name) string {
	switch n.Space {
	case "":
		return n.Local
	case xmlURL:
		return "xml:" + n.Local
	}
	return n.Space + ":" + n.Local
}

// spaceAttrs replaces each literal tab, newline, carriage return, or CR LF pair in an
// attribute value with one space, as an XML 1.0 parser does. Character references
// such as &#9; do not change. Comments, CDATA, and processing instructions are copied.
func spaceAttrs(data []byte) []byte {
	out := make([]byte, 0, len(data))
	copyTo := func(i int, end string) int {
		j := bytes.Index(data[i:], []byte(end))
		if j < 0 {
			j = len(data)
		} else {
			j += i + len(end)
		}
		out = append(out, data[i:j]...)
		return j
	}
	for i := 0; i < len(data); {
		rest := data[i:]
		switch {
		case bytes.HasPrefix(rest, []byte("<!--")):
			i = copyTo(i, "-->")
		case bytes.HasPrefix(rest, []byte("<![CDATA[")):
			i = copyTo(i, "]]>")
		case bytes.HasPrefix(rest, []byte("<?")):
			i = copyTo(i, "?>")
		case data[i] == '<':
			i = copyTag(data, i, &out)
		default:
			out = append(out, data[i])
			i++
		}
	}
	return out
}

// copyTag copies one tag that starts at i and returns the index after its ">".
func copyTag(data []byte, i int, out *[]byte) int {
	var quote byte
	for i < len(data) {
		c := data[i]
		i++
		switch {
		case quote != 0 && c == quote:
			quote = 0
		case quote != 0 && (c == '\t' || c == '\n' || c == '\r'):
			if c == '\r' && i < len(data) && data[i] == '\n' {
				i++
			}
			c = ' '
		case quote == 0 && (c == '"' || c == '\''):
			quote = c
		case quote == 0 && c == '>':
			*out = append(*out, c)
			return i
		}
		*out = append(*out, c)
	}
	return i
}

// parseTree parses data into an element tree. Comments and processing instructions are dropped.
func parseTree(data []byte) (*element, error) {
	d := xml.NewDecoder(bytes.NewReader(spaceAttrs(data)))
	var root *element
	var stack []*element
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			el := &element{tag: qname(t.Name)}
			for _, a := range t.Attr {
				if a.Name.Space == "xmlns" || (a.Name.Space == "" && a.Name.Local == "xmlns") {
					continue // a namespace declaration, not an attribute
				}
				el.attrs = append(el.attrs, a)
			}
			if len(stack) == 0 {
				if root != nil {
					return nil, errors.New("junk after document element")
				}
				root = el
			} else {
				parent := stack[len(stack)-1]
				parent.kids = append(parent.kids, el)
			}
			stack = append(stack, el)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.CharData:
			s := string(t)
			if len(stack) == 0 {
				if strings.TrimSpace(s) != "" {
					return nil, errors.New("text outside the document element")
				}
				continue
			}
			parent := stack[len(stack)-1]
			if len(parent.kids) == 0 {
				parent.text += s
			} else {
				parent.kids[len(parent.kids)-1].tail += s
			}
		}
	}
	if root == nil {
		return nil, errors.New("no element found")
	}
	return root, nil
}

func (e *element) get(name string) (string, bool) {
	for _, a := range e.attrs {
		if qname(a.Name) == name {
			return a.Value, true
		}
	}
	return "", false
}

func (e *element) attr(name string) string {
	v, _ := e.get(name)
	return v
}

// findAll follows a slash path of direct child tags, like ElementTree findall.
func (e *element) findAll(path string) []*element {
	cur := []*element{e}
	for _, step := range strings.Split(path, "/") {
		var next []*element
		for _, c := range cur {
			for _, k := range c.kids {
				if k.tag == step {
					next = append(next, k)
				}
			}
		}
		cur = next
	}
	return cur
}

func (e *element) find(path string) *element {
	if all := e.findAll(path); len(all) > 0 {
		return all[0]
	}
	return nil
}

// iter calls fn for e and each descendant with the tag, in document order.
func (e *element) iter(tag string, fn func(*element)) {
	if e.tag == tag {
		fn(e)
	}
	for _, k := range e.kids {
		k.iter(tag, fn)
	}
}

// allText is the text of e and all descendants, without the tail of e.
func (e *element) allText() string {
	var b strings.Builder
	var walk func(*element)
	walk = func(x *element) {
		b.WriteString(x.text)
		for _, k := range x.kids {
			walk(k)
			b.WriteString(k.tail)
		}
	}
	walk(e)
	return b.String()
}
