package main

import "fmt"
import "strings"

func main() {
	var s string
	fmt.Scanln(&s)
	var wp = "roygbv"
	var n, p = 0, 0
	for _, st := range s {
		var np = strings.IndexRune(wp, st)
		n += np - p
		if np <= p { n += len(wp) }
		p = np
	}
	fmt.Print(n)
	n, p = 0, 0
	for len(s) > 0 {
		var m, mi, mp = 0, 0, 0
		for i, st := range s {
			var np = strings.IndexRune(wp, st)
			var d = np - p
			if np <= p { d += len(wp) }
			if d > m {
				m = d; mi = i; mp = np
			}
		}
		n += m
		p = mp
		s = s[0:mi] + s[mi+1:]
	}
	fmt.Println("", n)
}
