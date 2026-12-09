package main

import "bufio"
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
	for c {
		c = false
		for y := range len(grid) {
			for x := 0; x < len(grid[y]); x++ {
				if t(x, y) != '.' { continue }
				// |
				if in(x, y - 1, []byte{'|', 'F', '7'}) && in(x, y + 1, []byte{'|', 'L', 'J'}) ||
				   in(x - 1, y, []byte{'#', '|', 'J', '7'}) && in(x + 1, y, []byte{'#', '|', 'L', 'F'}) {
					grid[y][x] = '|'; c = true
				}
				// -
				if  in(x - 1, y, []byte{'-', 'F', 'L'}) && in(x + 1, y, []byte{'-', '7', 'J'}) ||
					in(x, y - 1, []byte{'#', '-', 'J', 'L'}) && in(x, y + 1, []byte{'#', '-', '7', 'F'}) {
					grid[y][x] = '-'; c = true
				}
				// F
				if in(x, y + 1, []byte{'|', 'L', 'J'}) && in(x + 1, y, []byte{'-', '7', 'J'}) ||
					in(x - 1, y, []byte{'#', '|', 'J', '7'}) && in(x, y - 1, []byte{'#', '-', 'J', 'L'}) {
					grid[y][x] = 'F'; c = true
				}
				// L
				if in(x, y - 1, []byte{'|', '7', 'F'}) && in(x + 1, y, []byte{'-', 'J', '7'}) ||
					in(x - 1, y, []byte{'#', '|', 'J', '7'}) && in(x, y + 1, []byte{'#', '-', '7', 'F'}) {
					grid[y][x] = 'L'; c = true
				}
				// 7
				if 	in(x, y + 1, []byte{'|', 'L', 'J'}) && in(x - 1, y, []byte{'-', 'F', 'L'}) ||
					in(x + 1, y, []byte{'#', '|', 'F', 'L'}) && in(x, y - 1, []byte{'#', '-', 'J', 'L'}) {
					grid[y][x] = '7'; c = true
				}
				// J
				if in(x, y - 1, []byte{'|', '7', 'F'}) && in(x - 1, y, []byte{'-', 'F', 'L'}) ||
					in(x + 1, y, []byte{'#', '|', 'F', 'L'}) && in(x, y + 1, []byte{'#', '-', '7', 'F'}) {
					grid[y][x] = 'J'; c = true
				}
			}
		}
	}
	// for y := range len(grid) {
	// 	fmt.Println(string(grid[y]))
	// }
	var s = 0
	for y := range len(grid) {
		for x := 0; x < len(grid[y]); x++ {
			if in(x, y, []byte{'#', '.'}) { continue }
			var b = 1
			switch t(x, y) {
			case '|': b = 2
			case '-': b = 3
			case 'F': b = 5
			case '7': b = 7
			case 'L': b = 11
			case 'J': b = 13
			}
			s += b * (1 + y + x * 1000)
		}
	}
	fmt.Println(s)
}
