package main

import "bufio"
import "strconv"
import "fmt"
import "os"
import "slices"
import "strings"

type pos struct{ x, y int }

func main() {
	var sc = bufio.NewScanner(os.Stdin)
	var conns = make(map[int][]int)
	for sc.Scan() {
		var ids = strings.Split(sc.Text(), "-")
		for _, scid := range strings.Split(ids[1], ",") {
			var id, _ = strconv.ParseInt(ids[0], 10, 32)
			var cid, _ = strconv.ParseInt(scid, 10, 32)
			conns[int(id)] = append(conns[int(id)], int(cid))
			conns[int(cid)] = append(conns[int(cid)], int(id))
		}
	}
	var cc = make(map[int][]int)
	for l, n := range conns { cc[l] = n }
	for len(cc) > 9 {
		var peel = make(map[int][]int)
		for n, c := range cc {
			if len(c) < 4 { continue }
			var cn = make([]int, len(c))
			copy(cn, c)
			peel[n] = cn
		}
		for n, c := range peel {
			peel[n] = slices.DeleteFunc(c, func (e int) bool {
				var _, found = peel[e]
				return !found
			})
		}
		cc = peel
	}
	for n, c := range cc {
		if len(c) == 4 { fmt.Print(n) }
	}
	var grid = toGrid(conns)
	var poss = map[int]pos{}
	for y, row := range grid {
		for x, id := range row {
			poss[id] = pos{x, y}
		}
	}
	var a = [3]pos{{47, 30}, {29, 59}, {56, 35}}
	for _, f := range flips() {
		p1, p2, p3 := f(poss[1]), f(poss[2]), f(poss[3])
		if sub(p2, p1) == sub(a[1], a[0]) &&
		   sub(p3, p1) == sub(a[2], a[0]) {
			p := add(sub(f(poss[2026]), p1), a[0])
			fmt.Printf(" %d,%d\n", p.x, p.y)
			return
		}
	}

}

func flips() []func(pos) pos {
	return []func(pos) pos{
		func(p pos) pos { return pos{p.x, p.y} },
		func(p pos) pos { return pos{-p.y, p.x} },
		func(p pos) pos { return pos{-p.x, -p.y} },
		func(p pos) pos { return pos{p.y, -p.x} },
		func(p pos) pos { return pos{-p.x, p.y} },
		func(p pos) pos { return pos{p.y, p.x} },
		func(p pos) pos { return pos{p.x, -p.y} },
		func(p pos) pos { return pos{-p.y, -p.x} },
	}
}

func sub(a, b pos) pos { return pos{a.x - b.x, a.y - b.y} }
func add(a, b pos) pos { return pos{a.x + b.x, a.y + b.y} }

func toGrid(adj map[int][]int) [][]int {
	var corner int
	for id, nb := range adj {
		if len(nb) == 2 {
			corner = id
			break
		}
	}
	var row = []int{corner}
	var used = map[int]bool{corner: true}
	for cur := corner; len(row) == 1 || len(adj[cur]) > 2; {
		for _, nb := range adj[cur] {
			if !used[nb] && len(adj[nb]) < 4 {
				cur = nb
				break
			}
		}
		row = append(row, cur)
		used[cur] = true
	}
	grid := [][]int{row}
	for len(grid) < len(row) {
		next := make([]int, len(row))
		for x, above := range grid[len(grid)-1] {
			for _, nb := range adj[above] {
				if !used[nb] { next[x] = nb }
			}
		}
		for _, id := range next { used[id] = true }
		grid = append(grid, next)
	}
	return grid
}
