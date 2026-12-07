package main

import "bufio"
import "fmt"
import "os"
import "strconv"
import "strings"

func main() {
	var sc = bufio.NewScanner(os.Stdin)
	var rules = make(map[string]string)
	var arules = make([][2]string, 0)
	for sc.Scan() {
		var s = strings.Split(sc.Text(), " is ")
		rules[s[0]] = s[1]
		arules = append(arules, [2]string{s[0], s[1]})
	}
	var coords func (n string) [2]int
	coords = func(n string) [2]int {
		var r = rules[n]
		if strings.HasPrefix(r, "at ") {
			var s = strings.Split(r[3:], ",")
			return [2]int{toint(s[0]), toint(s[1])}
		}
		if strings.HasPrefix(r, "between ") {
			var s = strings.Split(r[8:], " and ")
			var c1, c2 = coords(s[0]), coords(s[1])
			return [2]int{(c1[0] + c2[0]) / 2, (c1[1] + c2[1]) / 2}
		}
		var s = strings.Split(r, " from ")
		var ss = strings.Split(s[0], ",")
		var d = [2]int{toint(ss[0]), toint(ss[1])}
		var c = coords(s[1])
		return [2]int{c[0] + d[0], c[1] + d[1]}
	}
	var shovel = coords("SHOVEL")
	fmt.Printf("%d,%d\n", shovel[0], shovel[1])
}

func toint(s string) int {
	var i, _ = strconv.ParseInt(s, 10, 32)
	return int(i)
}
