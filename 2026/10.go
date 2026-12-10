package main

import "bufio"
import "fmt"
import "os"

func main() {
	var sc = bufio.NewScanner(os.Stdin)
	var grid = make([][]byte, 0)
	var res1, res2 = int64(1), int64(1)
	for sc.Scan() {
		var l = sc.Text()
		if len(l) == 0 {
			res1 *= int64(instr(grid))
			res2 *= int64(instrAll(grid))
			grid = make([][]byte, 0)
			continue
		}
		grid = append(grid, []byte(l))
	}
	res1 *= int64(instr(grid))
	res2 *= int64(instrAll(grid))
	fmt.Printf("%d %d\n", res1, res2)
}

func instr(g [][]byte) int {
	type pos struct { r, c int }
	var robots = make(map[pos]bool)
	var shelters = make(map[pos]bool)
	for r := range len(g) {
		for c := 0; c < len(g[r]); c++ {
			switch g[r][c] {
			case '@': robots[pos{r, c}] = true
			case 'S': shelters[pos{r, c}] = true
			}
		}
	}
	var i = 0
	for r, _ := range robots {
		type st struct { p pos; i int }
		var q = make([]st, 0)
		var ps = make(map[pos]bool)
		q = append(q, st{r, 0})
		for len(q) > 0 {
			var s = q[0]
			q = q[1:]
			if ps[s.p] { continue }
			ps[s.p] = true
			if shelters[s.p] {
				i += s.i
				break
			}
			for _, d := range [][2]int{ { -1, 0 }, { 0, 1 }, { 1, 0 }, { 0, -1 } } {
				var np = pos{ s.p.r + d[0], s.p.c + d[1] }
				if g[np.r][np.c] != '#' && g[np.r][np.c] != '@' {
					q = append(q, st{ np, s.i + 1 })
				}
			}
		}
	}
	return i
}

func instrAll(g [][]byte) int {
	type pos struct { r, c int }
	var robots = make([]pos, 0)
	var shelters = make([]pos, 0)
	for r := range len(g) {
		for c := 0; c < len(g[r]); c++ {
			switch g[r][c] {
			case '@': robots = append(robots, pos{r, c})
			case 'S': shelters = append(shelters, pos{r, c})
			}
		}
	}
	var dirs = [][2]int{ { -1, 0 }, { 0, 1 }, { 1, 0 }, { 0, -1 } }
	var dist = make(map[pos]int)
	var bq = make([]pos, 0)
	for _, s := range shelters {
		dist[s] = 0
		bq = append(bq, s)
	}
	for len(bq) > 0 {
		var p = bq[0]
		bq = bq[1:]
		for _, d := range dirs {
			var np = pos{p.r + d[0], p.c + d[1]}
			if g[np.r][np.c] == '#' { continue }
			if _, ok := dist[np]; !ok {
				dist[np] = dist[p] + 1
				bq = append(bq, np)
			}
		}
	}
	var h = func(rs []pos) int {
		var m = 0
		for _, r := range rs {
			var d, ok = dist[r]
			if !ok { return 1 << 30 }
			if d > m { m = d }
		}
		return m
	}
	var key = func(rs []pos) string {
		var k = ""
		for _, p := range rs { k += fmt.Sprintf("r(%d,%d)", p.r, p.c) }
		return k
	}
	type st struct { p []pos; i, f int }
	var q = make([]st, 0)
	var push = func(s st) {
		q = append(q, s)
		var i = len(q) - 1
		for i > 0 {
			var par = (i - 1) / 2
			if q[par].f <= q[i].f { break }
			q[par], q[i] = q[i], q[par]
			i = par
		}
	}
	var pop = func() st {
		var s = q[0]
		var last = len(q) - 1
		q[0] = q[last]
		q = q[:last]
		var i = 0
		for {
			var l, r, m = 2*i + 1, 2*i + 2, i
			if l < len(q) && q[l].f < q[m].f { m = l }
			if r < len(q) && q[r].f < q[m].f { m = r }
			if m == i { break }
			q[m], q[i] = q[i], q[m]
			i = m
		}
		return s
	}
	var best = make(map[string]int)
	best[key(robots)] = 0
	push(st{robots, 0, h(robots)})
	for len(q) > 0 {
		var s = pop()
		if best[key(s.p)] < s.i { continue }
		if h(s.p) == 0 { return s.i }
		for _, d := range dirs {
			var nr = make([]pos, len(s.p))
			for j, r := range s.p {
				var np = pos{r.r + d[0], r.c + d[1]}
				if g[np.r][np.c] != '#' { nr[j] = np } else { nr[j] = r }
			}
			var k = key(nr)
			if b, ok := best[k]; ok && b <= s.i + 1 { continue }
			best[k] = s.i + 1
			push(st{nr, s.i + 1, s.i + 1 + h(nr)})
		}
	}
	return 0
}