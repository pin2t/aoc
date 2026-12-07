package main

import "bufio"
import "math/big"
import "regexp"
import "fmt"
import "os"
import "strconv"
import "strings"

func main() {
	var sc = bufio.NewScanner(os.Stdin)
	var rules = make(map[string]string)
	var rels = make([]relation, 0)
	for sc.Scan() {
		var s = strings.Split(sc.Text(), " is ")
		rules[s[0]] = s[1]
		var r relation
		if m := reAt.FindStringSubmatch(sc.Text()); m != nil {
			var x, _ = strconv.ParseInt(m[2], 10, 64)
			var y, _ = strconv.ParseInt(m[3], 10, 64)
			r = relation{"at", []string{m[1]}, [2]int64{x, y}}
		} else if m := reOffset.FindStringSubmatch(sc.Text()); m != nil {
			var dx, _ = strconv.ParseInt(m[2], 10, 64)
			var dy, _ = strconv.ParseInt(m[3], 10, 64)
			r = relation{"offset", []string{m[1], m[4]}, [2]int64{dx, dy}}
		} else if m := reBetween.FindStringSubmatch(sc.Text()); m != nil {
			r = relation{"between", []string{m[1], m[2], m[3]}, [2]int64{}}
		}
		rels = append(rels, r)
	}
	var coords func (n string) [2]int
	coords = func(n string) [2]int {
		var r = rules[n]
		if strings.HasPrefix(r, "at ") {
			var s = strings.Split(r[3:], ",")
			return [2]int{toint(s[0]), toint(s[1])}
		}
		if strings.HasPrefix(r, "between ") {
			var s = strings.Split(r[8:], " and ")
			var c1, c2 = coords(s[0]), coords(s[1])
			return [2]int{(c1[0] + c2[0]) / 2, (c1[1] + c2[1]) / 2}
		}
		var s = strings.Split(r, " from ")
		var ss = strings.Split(s[0], ",")
		var d = [2]int{toint(ss[0]), toint(ss[1])}
		var c = coords(s[1])
		return [2]int{c[0] + d[0], c[1] + d[1]}
	}
	var shovel = coords("SHOVEL")
	fmt.Printf("%d,%d", shovel[0], shovel[1])
	var idx = map[string]int{}
	for _, r := range rels {
		for _, n := range r.names {
			if _, ok := idx[n]; !ok { idx[n] = len(idx) }
		}
	}
	var target = idx["X"]
	var sol = solve(build(rels, idx, 0))
	var c1 = sol[target]
	sol = solve(build(rels, idx, 1))
	var c2 = sol[target]
	fmt.Printf(" %s,%s\n", c1.RatString(), c2.RatString())
}

func toint(s string) int {
	var i, _ = strconv.ParseInt(s, 10, 32)
	return int(i)
}

type relation struct {
	kind  string
	names []string
	d     [2]int64
}

type row struct {
	coef map[int]*big.Rat
	rhs  *big.Rat
}

var	reAt      = regexp.MustCompile(`^(\w+) is at (-?\d+),(-?\d+)$`)
var	reOffset  = regexp.MustCompile(`^(\w+) is ([+-]\d+),([+-]\d+) from (\w+)$`)
var	reBetween = regexp.MustCompile(`^(\w+) is between (\w+) and (\w+)$`)

func build(rels []relation, idx map[string]int, c int) []row {
	var rows = make([]row, 0, len(rels))
	for _, r := range rels {
		var coef = map[int]*big.Rat{}
		var add = func(name string, v int64) {
			var i = idx[name]
			if coef[i] == nil { coef[i] = new(big.Rat) }
			coef[i].Add(coef[i], big.NewRat(v, 1))
			if coef[i].Sign() == 0 { delete(coef, i) }
		}
		var rhs = new(big.Rat)
		switch r.kind {
		case "at":
			add(r.names[0], 1)
			rhs.SetInt64(r.d[c])
		case "offset":
			add(r.names[0], 1)
			add(r.names[1], -1)
			rhs.SetInt64(r.d[c])
		case "between":
			add(r.names[0], 2)
			add(r.names[1], -1)
			add(r.names[2], -1)
		}
		rows = append(rows, row{coef, rhs})
	}
	return rows
}

func sub(dst *row, f *big.Rat, src row) {
	var tmp = new(big.Rat)
	for k, v := range src.coef {
		tmp.Mul(f, v)
		if dst.coef[k] == nil { dst.coef[k] = new(big.Rat) }
		dst.coef[k].Sub(dst.coef[k], tmp)
		if dst.coef[k].Sign() == 0 { delete(dst.coef, k) }
	}
	dst.rhs.Sub(dst.rhs, tmp.Mul(f, src.rhs))
}

func solve(rows []row) map[int]*big.Rat {
	var pivots = map[int]*row{}
	for _, r := range rows {
		var cur = r
		for {
			var k, found = 0, false
			for v := range cur.coef {
				if _, ok := pivots[v]; ok {
					k, found = v, true
					break
				}
			}
			if !found { break }
			sub(&cur, new(big.Rat).Set(cur.coef[k]), *pivots[k])
		}
		if len(cur.coef) == 0 { continue }
		var k = -1
		for v := range cur.coef {
			if k == -1 || v < k { k = v }
		}
		var inv = new(big.Rat).Inv(cur.coef[k])
		for v, c := range cur.coef {
			c.Mul(c, inv)
			cur.coef[v] = c
		}
		cur.rhs.Mul(cur.rhs, inv)
		for _, p := range pivots {
			if g, ok := p.coef[k]; ok {
				sub(p, new(big.Rat).Set(g), cur)
			}
		}
		pivots[k] = &cur
	}
	var sol = map[int]*big.Rat{}
	for k, p := range pivots {
		if len(p.coef) == 1 { sol[k] = p.rhs }
	}
	return sol
}

