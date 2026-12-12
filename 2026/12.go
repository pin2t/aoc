package main

import "bufio"
import "fmt"
import "os"
import "strings"

const INF = int64(1) << 62

type Room struct {
	Name     byte
	Template []string
	Mundane  []string
}

type Sum struct {
	P int
	D [][]int64
}

type edge struct {
	to int
	w  int64
}

type item struct {
	d int64
	v int
}

type pq []item

func (p *pq) push(x item) {
	*p = append(*p, x)
	var a = *p
	var i = len(a) - 1
	for i > 0 {
		var j = (i - 1) / 2
		if a[j].d <= a[i].d { break }
		a[i], a[j] = a[j], a[i]
		i = j
	}
}

func (p *pq) pop() item {
	var a = *p
	var x = a[0]
	var n = len(a) - 1
	a[0] = a[n]
	a = a[:n]
	var i = 0
	for {
		var l, m = 2*i + 1, i
		if l < n && a[l].d < a[m].d { m = l }
		if l+1 < n && a[l+1].d < a[m].d { m = l + 1 }
		if m == i { break }
		a[i], a[m] = a[m], a[i]
		i = m
	}
	*p = a
	return x
}

func dijkstra(adj [][]edge, src []int) []int64 {
	var dist = make([]int64, len(adj))
	var i int
	for i = range dist { dist[i] = INF }
	var h = &pq{}
	var s int
	for _, s = range src {
		dist[s] = 0
		h.push(item{0, s})
	}
	for len(*h) > 0 {
		var it = h.pop()
		if it.d > dist[it.v] { continue }
		var e edge
		for _, e = range adj[it.v] {
			var nd = it.d + e.w
			if nd < dist[e.to] {
				dist[e.to] = nd
				h.push(item{nd, e.to})
			}
		}
	}
	return dist
}

func roomSum(r *Room, n int) Sum {
	var mu = r.Mundane
	var h = n / 2
	var doors = [4][2]int{{h, 0}, {h, n - 1}, {0, h}, {n - 1, h}}
	var dirs = [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	var D = make([][]int64, 4)
	var s, t, i int
	for s = 0; s < 4; s++ {
		var dist = make([]int, n*n)
		for i = range dist { dist[i] = -1 }
		var st = doors[s][0]*n + doors[s][1]
		dist[st] = 0
		var q = []int{st}
		var k int
		for k = 0; k < len(q); k++ {
			var v = q[k]
			var y, x = v / n, v % n
			var d [2]int
			for _, d = range dirs {
				var yy, xx = y + d[0], x + d[1]
				if yy < 0 || xx < 0 || yy >= n || xx >= n || mu[yy][xx] != '.' || dist[yy*n+xx] >= 0 {
					continue
				}
				dist[yy*n+xx] = dist[v] + 1
				q = append(q, yy*n+xx)
			}
		}
		D[s] = make([]int64, 4)
		for t = 0; t < 4; t++ {
			var d = dist[doors[t][0]*n+doors[t][1]]
			if d < 0 {
				D[s][t] = INF
			} else {
				D[s][t] = int64(d)
			}
		}
	}
	return Sum{1, D}
}

func graph(tpl []string, n int, subs map[byte]Sum) ([][]edge, int) {
	var P = subs[tpl[0][0]].P
	var K = 4 * P
	var adj = make([][]edge, n*n*K)
	var i, j, a, b, p int
	for i = 0; i < n; i++ {
		for j = 0; j < n; j++ {
			var S = subs[tpl[i][j]]
			var base = (i*n + j) * K
			for a = 0; a < K; a++ {
				for b = 0; b < K; b++ {
					if a != b && S.D[a][b] < INF {
						adj[base+a] = append(adj[base+a], edge{base + b, S.D[a][b]})
					}
				}
			}
			for p = 0; p < P; p++ {
				if j+1 < n {
					var u, v = base + 1*P + p, (i*n+j+1)*K + 0*P + p
					adj[u] = append(adj[u], edge{v, 1})
					adj[v] = append(adj[v], edge{u, 1})
				}
				if i+1 < n {
					var u, v = base + 3*P + p, ((i+1)*n+j)*K + 2*P + p
					adj[u] = append(adj[u], edge{v, 1})
					adj[v] = append(adj[v], edge{u, 1})
				}
			}
		}
	}
	return adj, P
}

func ports(n, P int, s int, refine bool) []int {
	var K = 4 * P
	var res []int
	var a, p, g int
	for a = 0; a < n; a++ {
		var i, j int
		switch s {
		case 0: i, j = a, 0
		case 1: i, j = a, n-1
		case 2: i, j = 0, a
		case 3: i, j = n-1, a
		}
		var base = (i*n + j) * K
		if refine {
			for p = 0; p < P; p++ { res = append(res, base+s*P+p) }
		} else {
			for g = 0; g < P/n; g++ { res = append(res, base+s*P+g*n+n/2) }
		}
	}
	return res
}

func steps(rooms map[byte]*Room, n int, top byte, expansions int, refinement int) int64 {
	var subs = map[byte]Sum{}
	var k byte
	var rm *Room
	for k, rm = range rooms {
		subs[k] = roomSum(rm, n)
	}
	var lvl, s, a, b int
	for lvl = 1; lvl <= expansions; lvl++ {
		var refine = lvl <= refinement
		var next = map[byte]Sum{}
		for k, rm = range rooms {
			var adj, P = graph(rm.Template, n, subs)
			var ps []int
			for s = 0; s < 4; s++ {
				ps = append(ps, ports(n, P, s, refine)...)
			}
			var D = make([][]int64, len(ps))
			for a = range ps {
				var dist = dijkstra(adj, []int{ps[a]})
				D[a] = make([]int64, len(ps))
				for b = range ps {
					D[a][b] = dist[ps[b]]
				}
			}
			next[k] = Sum{len(ps) / 4, D}
		}
		subs = next
	}
	var adj, P = graph(rooms[top].Template, n, subs)
	var dist = dijkstra(adj, ports(n, P, 0, true))
	var best = INF
	var p int
	for _, p = range ports(n, P, 1, true) {
		if dist[p] < best { best = dist[p] }
	}
	return best
}

func main() {
	var lines []string
	var sc = bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		lines = append(lines, strings.TrimRight(sc.Text(), "\r"))
	}
	var rooms = map[byte]*Room{}
	var sz = 0
	for i := 0; i < len(lines); i++ {
		if !strings.HasPrefix(lines[i], "Room \"") { continue }
		var name = lines[i][6]
		i += 2
		var rec []string
		for ; i < len(lines) && lines[i] != ""; i++ { rec = append(rec, lines[i]) }
		i++
		var mun []string
		for ; i < len(lines) && lines[i] != ""; i++ { mun = append(mun, lines[i]) }
		sz = len(rec)
		rooms[name] = &Room{name, rec, mun}
	}
	fmt.Println(steps(rooms, sz, 'T', 8, 1))
}
