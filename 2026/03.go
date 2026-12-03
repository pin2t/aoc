package main

import "bufio"
import "fmt"
import "os"
import "slices"

type pos struct { x, y int }
type isquare struct { i1, i2, i3, i4 int }

func main() {
	var sc = bufio.NewScanner(os.Stdin)
	var tr, atr =  make(map[pos]bool), make([]pos, 0)
	var rs, sq = make(map[isquare]bool), make(map[isquare]bool)
	var y = 0
	for sc.Scan() {
		for x, c := range sc.Text() {
			if c == '#' {
				tr[pos{x, y}] = true
				atr = append(atr, pos{x, y})
			}
		}
		y++
	}
	for i := 0; i < len(atr) - 1; i++ {
		for j := i + 1; j < len(atr); j++ {
			var t, ot = atr[i], atr[j]
			var dx, dy = ot.x - t.x, ot.y - t.y
			var p1, p2 = pos{ot.x - dy, ot.y + dx}, pos{t.x - dy, t.y + dx}
			if tr[p1] && tr[p2] {
				var idx = []int{i, j, slices.Index(atr, p1), slices.Index(atr, p2)}
				slices.Sort(idx)
				if dx == 0 || dy == 0 {  sq[isquare{idx[0], idx[1], idx[2], idx[3]}] = true }
				rs[isquare{idx[0], idx[1], idx[2], idx[3]}] = true
			}
		}
	}
	fmt.Println(len(sq), len(rs))
}
