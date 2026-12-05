package main

import "bufio"
import "math"
import "fmt"
import "os"
import "regexp"
import "strconv"
import "strings"

var reBtn = regexp.MustCompile("\\[([^\\[\\]]+)\\]")
var btns = make([]string, 0)
var ns = make(map[int]bool)

func push(v int, limit int, vlim int) {
	if limit == 0 { return }
	for _, b := range btns {
		var nv int
		switch b[1] {
		case 'b': nv = v / 10
		case 'o':
			var s = strconv.FormatInt(int64(v), 8)
			var vv, _ = strconv.ParseInt(s, 10, 32)
			nv = int(vv)
		case '*': nv = v * int(b[2] - '0')
		case '/': nv = v / int(b[2] - '0')
		default:
			if len(b) == 3 {
				nv = v * 10 + int(b[1] - '0')
			} else {
				var r = strings.ReplaceAll(strconv.FormatInt(int64(v), 10), strconv.FormatInt(int64(b[1] - '0'), 10), strconv.FormatInt(int64(b[4] - '0'), 10))
				var vv, _ = strconv.ParseInt(r, 10, 32)
				nv = int(vv)
			}
		}
		if vlim == math.MaxInt32 || (nv < vlim && !ns[nv]) {
			ns[nv] = true
			push(nv, limit - 1, vlim)
		}
	}
}

func main() {
	var sc = bufio.NewScanner(os.Stdin)
	sc.Scan()
	for _, b := range reBtn.FindAllString(sc.Text(), -1) { btns = append(btns, b) }
	push(0, 3, math.MaxInt32)
	var res int
	for v, _ := range ns { res += v}
	fmt.Print(res)
	ns = make(map[int]bool)
	push(0, math.MaxInt32, 10000)
	res = 0
	for v, _ := range ns { res += v}
	fmt.Println("", res)
}
