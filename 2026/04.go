package main

import "bufio"
import "fmt"
import "os"

func main() {
	var sc = bufio.NewScanner(os.Stdin)
	var isum = 0
	var big = ""
	for sc.Scan() {
		var c = sc.Text()
		isum += shortest(c)
		big += c
	}
	fmt.Println(isum, shortest(big))
}

func shortest(bc string) int {
	for l := 1; l <= len(bc); l++ {
		var subs = make([]string, 0)
		for i := 0; i < len(bc); i += l  {
			var s = bc[i:min(i+l, len(bc))]
			for len(s) < l { s += "?" }
			subs = append(subs, s)
		}
		var match = true
		for i := 0; i < l && match; i++ {
			var m, c = true, byte(' ')
			for j := 0; j < len(subs) && m; j++ {
				if subs[j][i] == '?' { continue }
				if c == ' ' { c = subs[j][i] }
				if c != subs[j][i] { m = false }
			}
			if !m { match = false }
		}
		if match { return l }
	}
	return len(bc)
}
