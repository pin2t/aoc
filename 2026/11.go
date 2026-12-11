package main

import "bufio"
import "fmt"
import "os"
import "regexp"
import "sort"
import "strconv"

func main() {
	var prog []instr
	var sc = bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		var m = re.FindStringSubmatch(sc.Text())
		if m == nil { continue }
		var i = instr{}
		if m[1] != "" {
			i.add, i.x = true, atoi(m[1])
		} else {
			i.x = atoi(m[2])
		}
		if m[3] != "" { i.op, i.y = m[3][0], atoi(m[4]) }
		prog = append(prog, i)
	}
	var id = int64(2026)
	for _, i := range prog {
		var nid int64
		if i.add { nid = id + i.x } else { nid = i.x - id }
		switch i.op {
		case '<': if id < i.y { id = nid }
		case '>': if id > i.y { id = nid }
		default: id = nid
		}
	}
	fmt.Print(id)
	var set = []rng{{2026, 2026}}
	for i := len(prog) - 1; i >= 0; i-- {
		var in = prog[i]
		var t, f = rng{-inf, inf}, rng{1, 0}
		switch in.op {
		case '<': t, f = rng{-inf, in.y - 1}, rng{in.y, inf}
		case '>': t, f = rng{in.y + 1, inf}, rng{-inf, in.y}
		}
		var next []rng
		for _, v := range set {
			var pre = rng{in.x - v.hi, in.x - v.lo}  // -
			if in.add { pre = rng{v.lo - in.x, v.hi - in.x} }
			if r, ok := clip(pre, t); ok { next = append(next, r) }
			if r, ok := clip(v, f); ok { next = append(next, r) }
		}
		set = merge(next)
	}
	var count = int64(0)
	for _, v := range set {
		count += v.hi - v.lo + 1
	}
	fmt.Println("", count)
}

type rng struct{ lo, hi int64 }
const inf = int64(1) << 61
type instr struct {
	add  bool
	op   byte    // <, >
	x, y int64
}

var re = regexp.MustCompile(`^acc = (?:acc \+ (-?\d+)|(-?\d+) - acc)(?: if acc ([<>]) (-?\d+))?$`)

func atoi(s string) int64 {
	var v, _ = strconv.ParseInt(s, 10, 64)
	return v
}

func clip(a rng, c rng) (rng, bool) {
	var r = rng{max(a.lo, c.lo), min(a.hi, c.hi)}
	return r, r.lo <= r.hi
}

func merge(s []rng) []rng {
	sort.Slice(s, func(i, j int) bool { return s[i].lo < s[j].lo })
	var res []rng
	for _, v := range s {
		if n := len(res); n > 0 && v.lo <= res[n-1].hi+1 {
			res[n-1].hi = max(res[n-1].hi, v.hi)
		} else {
			res = append(res, v)
		}
	}
	return res
}
