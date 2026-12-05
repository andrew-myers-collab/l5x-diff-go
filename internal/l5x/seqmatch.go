package l5x

import "sort"

// This file gives the same matching blocks as Python difflib.SequenceMatcher with
// no junk function. The original uses it, so the port must give the same pairs.

type block struct{ a, b, size int }

type opcode struct {
	tag            string
	i1, i2, j1, j2 int
}

type matcher[T comparable] struct {
	a, b []T
	b2j  map[T][]int
}

// newMatcher indexes b. With autojunk and 200 or more items in b, items that occur
// in more than 1% of b (plus one) are not used to start a match.
func newMatcher[T comparable](a, b []T, autojunk bool) *matcher[T] {
	m := &matcher[T]{a: a, b: b, b2j: map[T][]int{}}
	for j, x := range b {
		m.b2j[x] = append(m.b2j[x], j)
	}
	if n := len(b); autojunk && n >= 200 {
		limit := n/100 + 1
		for x, idx := range m.b2j {
			if len(idx) > limit {
				delete(m.b2j, x)
			}
		}
	}
	return m
}

// longest finds the longest equal run in a[alo:ahi] and b[blo:bhi]. Ties go to the
// earliest start in a, then in b.
func (m *matcher[T]) longest(alo, ahi, blo, bhi int) block {
	best := block{alo, blo, 0}
	j2len := map[int]int{}
	for i := alo; i < ahi; i++ {
		next := map[int]int{}
		for _, j := range m.b2j[m.a[i]] {
			if j < blo {
				continue
			}
			if j >= bhi {
				break
			}
			k := j2len[j-1] + 1
			next[j] = k
			if k > best.size {
				best = block{i - k + 1, j - k + 1, k}
			}
		}
		j2len = next
	}
	// Grow the match over items that were left out of the index.
	for best.a > alo && best.b > blo && m.a[best.a-1] == m.b[best.b-1] {
		best = block{best.a - 1, best.b - 1, best.size + 1}
	}
	for best.a+best.size < ahi && best.b+best.size < bhi && m.a[best.a+best.size] == m.b[best.b+best.size] {
		best.size++
	}
	return best
}

func (m *matcher[T]) blocks() []block {
	var found []block
	queue := [][4]int{{0, len(m.a), 0, len(m.b)}}
	for len(queue) > 0 {
		q := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		alo, ahi, blo, bhi := q[0], q[1], q[2], q[3]
		x := m.longest(alo, ahi, blo, bhi)
		if x.size == 0 {
			continue
		}
		found = append(found, x)
		if alo < x.a && blo < x.b {
			queue = append(queue, [4]int{alo, x.a, blo, x.b})
		}
		if x.a+x.size < ahi && x.b+x.size < bhi {
			queue = append(queue, [4]int{x.a + x.size, ahi, x.b + x.size, bhi})
		}
	}
	sort.Slice(found, func(i, j int) bool {
		if found[i].a != found[j].a {
			return found[i].a < found[j].a
		}
		return found[i].b < found[j].b
	})
	// Join blocks that touch.
	var out []block
	cur := block{}
	for _, x := range found {
		if cur.a+cur.size == x.a && cur.b+cur.size == x.b {
			cur.size += x.size
			continue
		}
		if cur.size > 0 {
			out = append(out, cur)
		}
		cur = x
	}
	if cur.size > 0 {
		out = append(out, cur)
	}
	return append(out, block{len(m.a), len(m.b), 0})
}

func (m *matcher[T]) opcodes() []opcode {
	var out []opcode
	i, j := 0, 0
	for _, x := range m.blocks() {
		switch {
		case i < x.a && j < x.b:
			out = append(out, opcode{"replace", i, x.a, j, x.b})
		case i < x.a:
			out = append(out, opcode{"delete", i, x.a, j, x.b})
		case j < x.b:
			out = append(out, opcode{"insert", i, x.a, j, x.b})
		}
		i, j = x.a+x.size, x.b+x.size
		if x.size > 0 {
			out = append(out, opcode{"equal", x.a, i, x.b, j})
		}
	}
	return out
}

// ratio is 2*M/T for two strings, compared by code point, with autojunk on.
func ratio(a, b string) float64 {
	ra, rb := []rune(a), []rune(b)
	total := len(ra) + len(rb)
	if total == 0 {
		return 1.0
	}
	matches := 0
	for _, x := range newMatcher(ra, rb, true).blocks() {
		matches += x.size
	}
	return 2.0 * float64(matches) / float64(total)
}
