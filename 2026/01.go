package main

import "bufio"
import "fmt"
import "os"
import "slices"
import "strconv"

func main() {
	var scanner = bufio.NewScanner(os.Stdin)
	var ns = make(map[int]int)
	for scanner.Scan() {
		var n, _ = strconv.ParseInt(scanner.Text(), 10, 32)
		ns[int(n)]++
	}
	var cmn = make([]int, 0)
	for i := 0; i < 3; i++ {
		var m, nn = 0, 0
		for n, c := range ns {
			if c > m && !slices.Contains(cmn, n) {
				nn = n
				m = c
			}
		}
		cmn = append(cmn, nn)
	}
	fmt.Print(cmn[0] * cmn[1] * cmn[2])
	cmn = make([]int, 0)
	for i := 0; i < 3; i++ {
		var m, nn = 10000000, 0
		for n, c := range ns {
			if c < m && !slices.Contains(cmn, n) {
				nn = n
				m = c
			}
		}
		cmn = append(cmn, nn)
	}
	fmt.Println("", cmn[0] * cmn[1] * cmn[2])
}
