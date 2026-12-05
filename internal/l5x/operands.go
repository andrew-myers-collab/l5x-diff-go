package l5x

import (
	"sort"
	"strings"
)

func isIdent(c byte) bool {
	return c == '_' || c == '.' || ('0' <= c && c <= '9') || ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}

// Operands returns the operand names of one rung text: each name that starts with a
// letter or "_" and is not directly followed by "(". Instruction mnemonics are skipped.
func Operands(text string) map[string]bool {
	out := map[string]bool{}
	for i := 0; i < len(text); {
		if !isIdent(text[i]) {
			i++
			continue
		}
		j := i
		for j < len(text) && isIdent(text[j]) {
			j++
		}
		c := text[i]
		startsName := c == '_' || ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
		if startsName && (j == len(text) || text[j] != '(') {
			out[strings.TrimRight(text[i:j], ".")] = true
		}
		i = j
	}
	return out
}

// OperandDetail gives "+name" for operands only in new and "-name" for operands only
// in old, each list sorted without case. The compare is not case sensitive.
func OperandDetail(old, new string) string {
	byLower := func(text string) map[string]string {
		m := map[string]string{}
		for x := range Operands(text) {
			m[strings.ToLower(x)] = x
		}
		return m
	}
	a, b := byLower(old), byLower(new)
	only := func(x, y map[string]string) []string {
		var keys []string
		for k := range x {
			if _, ok := y[k]; !ok {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		names := make([]string, len(keys))
		for i, k := range keys {
			names[i] = x[k]
		}
		return names
	}
	var parts []string
	for _, x := range only(b, a) {
		parts = append(parts, "+"+x)
	}
	for _, x := range only(a, b) {
		parts = append(parts, "-"+x)
	}
	return strings.Join(parts, " ")
}
