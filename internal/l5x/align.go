package l5x

import "sort"

// minRatio is the lowest character ratio at which a replaced pair is one change.
const minRatio = 0.5

// step is one result of align: op is equal, add, remove, change, or move.
type step struct {
	op       string
	old, new *Item
}

// align matches old and new rungs (or ST lines) by content, not by number.
func align(old, new []Item) []step {
	a := make([]string, len(old))
	for i, x := range old {
		a[i] = Norm(x.Text)
	}
	b := make([]string, len(new))
	for i, y := range new {
		b[i] = Norm(y.Text)
	}
	var steps []step
	for _, oc := range newMatcher(a, b, false).opcodes() {
		switch oc.tag {
		case "equal":
			for k := 0; k < oc.i2-oc.i1; k++ {
				steps = append(steps, step{"equal", &old[oc.i1+k], &new[oc.j1+k]})
			}
		case "delete":
			for i := oc.i1; i < oc.i2; i++ {
				steps = append(steps, step{"remove", &old[i], nil})
			}
		case "insert":
			for j := oc.j1; j < oc.j2; j++ {
				steps = append(steps, step{"add", nil, &new[j]})
			}
		default: // replace: pair items in order, then list the rest
			n := min(oc.i2-oc.i1, oc.j2-oc.j1)
			for k := 0; k < n; k++ {
				x, y := &old[oc.i1+k], &new[oc.j1+k]
				if ratio(a[oc.i1+k], b[oc.j1+k]) >= minRatio {
					steps = append(steps, step{"change", x, y})
				} else {
					steps = append(steps, step{"remove", x, nil}, step{"add", nil, y})
				}
			}
			for i := oc.i1 + n; i < oc.i2; i++ {
				steps = append(steps, step{"remove", &old[i], nil})
			}
			for j := oc.j1 + n; j < oc.j2; j++ {
				steps = append(steps, step{"add", nil, &new[j]})
			}
		}
	}
	return joinMoves(steps)
}

// joinMoves makes one move of a remove and an add with equal text, in old-number order.
func joinMoves(steps []step) []step {
	var removes, adds []int
	for i, s := range steps {
		switch s.op {
		case "remove":
			removes = append(removes, i)
		case "add":
			adds = append(adds, i)
		}
	}
	sort.SliceStable(removes, func(x, y int) bool { return steps[removes[x]].old.Number < steps[removes[y]].old.Number })
	sort.SliceStable(adds, func(x, y int) bool { return steps[adds[x]].new.Number < steps[adds[y]].new.Number })
	used := map[int]bool{}
	for _, i := range removes {
		text := Norm(steps[i].old.Text)
		for _, j := range adds {
			if !used[j] && Norm(steps[j].new.Text) == text {
				steps[i] = step{"move", steps[i].old, steps[j].new}
				used[j] = true
				break
			}
		}
	}
	out := steps[:0]
	for i, s := range steps {
		if !used[i] {
			out = append(out, s)
		}
	}
	return out
}
