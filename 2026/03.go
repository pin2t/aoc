package main

import "bufio"
import "fmt"
import "os"
import "slices"

type pos struct { x, y int }
type isquare struct { i1, i2, i3, i4 int }

func main() {
	var sc = bufio.NewScanner(os.Stdin)
	var tr =  make([]pos, 0)
	var rs, sq = make(map[isquare]bool), make(map[isquare]bool)
	var y = 0
	for sc.Scan() {
		for x, c := range sc.Text() {
			if c == '#' {
				tr = append(tr, pos{x, y})
			}
		}
		y++
	}
	for i := 0; i < len(tr) - 1; i++ {
		for j := i + 1; j < len(tr); j++ {
			var t, ot = tr[i], tr[j]
			var dx, dy = ot.x - t.x, ot.y - t.y
			var p1, p2 = pos{ot.x - dy, ot.y + dx}, pos{t.x - dy, t.y + dx}
			var i1, i2 = slices.Index(tr, p1), slices.Index(tr, p2)
			if i1 >= 0 && i2 >= 0 {
				var idx = []int{i, j, i1, i2}
				slices.Sort(idx)
				var s = isquare{idx[0], idx[1], idx[2], idx[3]}
				if dx == 0 || dy == 0 {  sq[s] = true }
				rs[s] = true
			}
		}
	}
	fmt.Println(len(sq), len(rs))
}
