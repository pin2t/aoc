package main

import "bufio"
import "sort"
import "fmt"
import "os"
import "strconv"

func main() {
	var scanner = bufio.NewScanner(os.Stdin)
	var ns = make(map[int]int)
	for scanner.Scan() {
		var n, _ = strconv.ParseInt(scanner.Text(), 10, 32)
		ns[int(n)]++
	}
	type pair struct { n, c int }
	var ans = make([]pair, 0, len(ns))
	for n, c := range ns { ans = append(ans, pair{n, c}) }
	sort.Slice(ans, func(i int, j int) bool { return ans[i].c <= ans[j].c })
	fmt.Println(ans[len(ans) - 1].n * ans[len(ans) - 2].n * ans[len(ans) - 3].n, ans[0].n * ans[1].n * ans[2].n)
}
