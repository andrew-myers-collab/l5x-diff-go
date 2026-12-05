package l5x

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
)

var (
	c14nText = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\r", "&#xD;")
	c14nAttr = strings.NewReplacer("&", "&amp;", "<", "&lt;", "\"", "&quot;",
		"\t", "&#x9;", "\n", "&#xA;", "\r", "&#xD;")
)

// ContentHash is the SHA-256 of the canonical XML (C14N 2.0, text stripped) of one
// element without its tail. Attribute order and indentation have no effect.
func contentHash(e *element) string {
	var b strings.Builder
	writeCanon(&b, e, false)
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

func writeCanon(b *strings.Builder, e *element, preserve bool) {
	if v, ok := e.get("xml:space"); ok {
		preserve = v == "preserve"
	}
	attrs := make([][2]string, 0, len(e.attrs))
	for _, a := range e.attrs {
		attrs = append(attrs, [2]string{qname(a.Name), a.Value})
	}
	sort.Slice(attrs, func(i, j int) bool { return attrs[i][0] < attrs[j][0] })

	b.WriteString("<" + e.tag)
	for _, a := range attrs {
		b.WriteString(" " + a[0] + `="` + c14nAttr.Replace(a[1]) + `"`)
	}
	b.WriteString(">")
	writeText(b, e.text, preserve)
	for _, k := range e.kids {
		writeCanon(b, k, preserve)
		writeText(b, k.tail, preserve)
	}
	b.WriteString("</" + e.tag + ">")
}

func writeText(b *strings.Builder, s string, preserve bool) {
	if !preserve {
		s = strings.TrimSpace(s)
	}
	b.WriteString(c14nText.Replace(s))
}
