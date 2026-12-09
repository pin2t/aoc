package main

import "bufio"
import "math/bits"
import "fmt"
import "os"
import "slices"

func main() {
	var sc = bufio.NewScanner(os.Stdin)
	var grid = make([][]byte, 0)
	for sc.Scan() {
		grid = append(grid, []byte(sc.Text()))
	}
	var t = func (x, y int) byte {
		if x < 0 || y < 0 || y >= len(grid) || x >= len(grid[y])  { return '#' }
		return grid[y][x]
	}
	var in = func (x, y int, ts []byte) bool { return slices.Contains(ts, t(x, y)) }
	var c = true
	var set = func (x, y int, tt byte) {
		grid[y][x] = tt
		c = true
	}
	for c {
		c = false
		for y := range len(grid) {
			for x := 0; x < len(grid[y]); x++ {
				if t(x, y) != '.' { continue }
				// |
				if in(x, y - 1, []byte{'|', 'F', '7'}) && in(x, y + 1, []byte{'|', 'L', 'J'}) ||
				   in(x - 1, y, []byte{'#', '|', 'J', '7'}) && in(x + 1, y, []byte{'#', '|', 'L', 'F'}) {
					set(x, y, '|')
				}
				// -
				if  in(x - 1, y, []byte{'-', 'F', 'L'}) && in(x + 1, y, []byte{'-', '7', 'J'}) ||
					in(x, y - 1, []byte{'#', '-', 'J', 'L'}) && in(x, y + 1, []byte{'#', '-', '7', 'F'}) {
					set(x, y, '-')
				}
				// F
				if in(x, y + 1, []byte{'|', 'L', 'J'}) && in(x + 1, y, []byte{'-', '7', 'J'}) ||
					in(x - 1, y, []byte{'#', '|', 'J', '7'}) && in(x, y - 1, []byte{'#', '-', 'J', 'L'}) {
					set(x, y, 'F')
				}
				// L
				if in(x, y - 1, []byte{'|', '7', 'F'}) && in(x + 1, y, []byte{'-', 'J', '7'}) ||
					in(x - 1, y, []byte{'#', '|', 'J', '7'}) && in(x, y + 1, []byte{'#', '-', '7', 'F'}) {
					set(x, y, 'L')
				}
				// 7
				if 	in(x, y + 1, []byte{'|', 'L', 'J'}) && in(x - 1, y, []byte{'-', 'F', 'L'}) ||
					in(x + 1, y, []byte{'#', '|', 'F', 'L'}) && in(x, y - 1, []byte{'#', '-', 'J', 'L'}) {
					set(x, y, '7')
				}
				// J
				if in(x, y - 1, []byte{'|', '7', 'F'}) && in(x - 1, y, []byte{'-', 'F', 'L'}) ||
					in(x + 1, y, []byte{'#', '|', 'F', 'L'}) && in(x, y + 1, []byte{'#', '-', '7', 'F'}) {
					set(x, y, 'J')
				}
			}
		}
	}
	fmt.Print(printTime(grid))
	var res2 = search(newState(grid))
	fmt.Println("", printTime(res2.grid))
}

const ( up = 1; right = 2; down  = 4; left  = 8 )
var dirs = [4]struct { bit, opp, dy, dx int}{
	{up, down, -1, 0},
	{right, left, 0, 1},
	{down, up, 1, 0},
	{left, right, 0, -1},
}

var tiles = []byte{'|', '-', 'F', '7', 'L', 'J'}
var conn = map[byte]int{'|': up | down, '-': left | right, 'F': right | down, '7': down | left, 'L': up | right, 'J': up | left}

type state struct {
	grid [][]byte
	cand [][]uint8
}

func (s *state) clone() *state {
	var t = &state{make([][]byte, len(s.grid)), make([][]uint8, len(s.cand))}
	for y := range s.grid {
		t.grid[y] = append([]byte(nil), s.grid[y]...)
		t.cand[y] = append([]uint8(nil), s.cand[y]...)
	}
	return t
}

func (s *state) inside(x, y int) bool {
	return y >= 0 && y < len(s.grid) && x >= 0 && x < len(s.grid[y]) && s.grid[y][x] != '#'
}

func possible(m uint8, bit int) bool {
	for i, t := range tiles {
		if m&(1<<i) != 0 && conn[t]&bit != 0 { return true }
	}
	return false
}

func certain(m uint8, bit int) bool {
	for i, t := range tiles {
		if m&(1<<i) != 0 && conn[t]&bit == 0 { return false }
	}
	return true
}

func without(m uint8, bit int) uint8 {
	for i, t := range tiles {
		if conn[t]&bit != 0 { m &^= 1 << i }
	}
	return m
}

func newState(grid [][]byte) *state {
	var s = &state{grid: grid, cand: make([][]uint8, len(grid))}
	for y := range grid {
		s.cand[y] = make([]uint8, len(grid[y]))
		for x, ch := range grid[y] {
			switch ch {
			case '#':
			case '.':
				s.cand[y][x] = 1<<6 - 1
			default:
				for i, t := range tiles {
					if t == ch { s.cand[y][x] = 1 << i }
				}
			}
		}
	}
	return s
}

func find(p []int, x int) int {
	for p[x] != x {
		p[x] = p[p[x]]
		x = p[x]
	}
	return x
}

func (s *state) propagate() bool {
	var ncells = 0
	for y := range s.grid {
		for x := range s.grid[y] {
			if s.grid[y][x] != '#' { ncells++ }
		}
	}
	var changed = false
	for changed {
		changed = false
		for y := 0; y < len(s.grid); y++ {
			for x := 0; x < len(s.grid[0]); x++ {
				var m = s.cand[y][x]
				if s.grid[y][x] == '#' { continue }
				for i, t := range tiles {
					if m&(1<<i) == 0 { continue }
					for _, d := range dirs {
						var want = conn[t]&d.bit != 0
						var nx, ny = x+d.dx, y+d.dy
						var ok = true
						if !s.inside(nx, ny) {
							ok = !want
						} else if nm := s.cand[ny][nx]; want {
							ok = possible(nm, d.opp)
						} else {
							ok = !certain(nm, d.opp)
						}
						if !ok {
							m &^= 1 << i
							break
						}
					}
				}
				if m == 0 { return false }
				if m != s.cand[y][x] {
					s.cand[y][x] = m
					changed = true
				}
			}
		}
		var p = make([]int, len(s.grid)*len(s.grid[0]))
		var sz = make([]int, len(s.grid)*len(s.grid[0]))
		for i := range p { p[i], sz[i] = i, 1 }
		for y := 0; y < len(s.grid); y++ {
			for x := 0; x < len(s.grid[y]); x++ {
				if s.grid[y][x] == '#' { continue }
				for _, d := range dirs[1:3] {
					if s.inside(x+d.dx, y+d.dy) && certain(s.cand[y][x], d.bit) {
						var a, b = find(p, y*len(s.grid[0])+x), find(p, (y+d.dy)*len(s.grid[0])+x+d.dx)
						if a == b {
							if sz[a] != ncells { return false }
						} else {
							p[a] = b
							sz[b] += sz[a]
						}
					}
				}
			}
		}
		for y := 0; y < len(s.grid); y++ {
			for x := 0; x < len(s.grid[0]); x++ {
				if s.grid[y][x] == '#' { continue }
				for _, d := range dirs[1:3] {
					var ny, nx = y+d.dy, x+d.dx
					if !s.inside(nx, ny) || certain(s.cand[y][x], d.bit) || !possible(s.cand[y][x], d.bit) {
						continue
					}
					var a = find(p, y*len(s.grid[0])+x)
					if a != find(p, ny*len(s.grid[0])+nx) || sz[a] == ncells { continue }
					s.cand[y][x] = without(s.cand[y][x], d.bit)
					s.cand[ny][nx] = without(s.cand[ny][nx], d.opp)
					if s.cand[y][x] == 0 || s.cand[ny][nx] == 0 { return false }
					changed = true
				}
			}
		}
	}
	for y := range s.grid {
		for x := range s.grid[y] {
			if m := s.cand[y][x]; s.grid[y][x] != '#' && bits.OnesCount8(m) == 1 {
				s.grid[y][x] = tiles[bits.TrailingZeros8(m)]
			}
		}
	}
	return true
}

func search(s *state) *state {
	if !s.propagate() { return nil }
	var by, bx, best = -1, -1, 7
	for y := range s.grid {
		for x := range s.grid[y] {
			if s.grid[y][x] == '.' {
				if n := bits.OnesCount8(s.cand[y][x]); n < best {
					by, bx, best = y, x, n
				}
			}
		}
	}
	if by == -1 { return s }
	for i := range tiles {
		if s.cand[by][bx]&(1<<i) == 0 { continue }
		var t = s.clone()
		t.cand[by][bx] = 1 << i
		if res := search(t); res != nil { return res }
	}
	return nil
}

func printTime(g [][]byte) int64 {
	var base = map[byte]int{'|': 2, '-': 3, 'F': 5, '7': 7, 'L': 11, 'J': 13}
	var s = int64(0)
	for y := range len(g) {
		for x := 0; x < len(g[y]); x++ {
			if g[y][x] == '.' || g[y][x] == '#' { continue }
			s += int64(base[g[y][x]] * (1 + y + x * 1000))
		}
	}
	return s
}
