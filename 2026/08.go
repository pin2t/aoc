package main

import "bufio"
import "math"
import "fmt"
import "os"
import "strconv"
import "strings"

func main() {
	var in = make(map[string]string)
	var sc = bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		var s = strings.Split(sc.Text(), ": ")
		in[s[0]] = s[1]
	}
	var seed = in["Seed"]
	var p = seed
	var s, _ = strconv.ParseInt(in["Password start"], 10, 32)
	var l, _ = strconv.ParseInt(in["Password length"], 10, 32)
	for i := 1;len(p) < int(s + l); i++ {
		p = p + reverse(p[i-1:i+i-1])
	}
	fmt.Print(p[s-1:s+l-1])
	var b strings.Builder
	for i := int64(0); i < l; i++ {
		var l0 = int64(len(seed))
		var pp = s+int64(100000000000000)+i
		for pp > l0 {
			var n = int64(math.Sqrt(2 * float64(pp-l0)))
			for n > 0 && length(l0, n-1) >= pp { n-- }
			for length(l0, n) < pp { n++ }
			var k = pp - length(l0, n-1)
			pp = 2*n - k
		}
		b.WriteByte(seed[pp-1])
	}
	fmt.Println("", b.String())
}

func reverse(s string) string {
	var res = ""
    for i := len(s) - 1; i >= 0; i-- { res += s[i:i+1] }
	return res
}
func length(l0, n int64) int64 { return l0 + n*(n+1)/2 }
