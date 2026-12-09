package main

import (
	"aoc2026/util"
	"cmp"
	_ "embed"
	"fmt"
	"slices"
	"strings"

	"github.com/alex-ant/gomath/gaussian-elimination"
	"github.com/alex-ant/gomath/rational"

	"gonum.org/v1/gonum/mat"
)

//go:embed input.txt
var input string

func main() {
	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

const LOC = "A"
const DIF = "D"
const BET = "W"

var r rational.Rational

type cond struct {
	op   string
	loc  util.P
	dif  util.P
	rel1 string
	rel2 string
}

var c map[string][]cond

func solve(n string) (util.P, bool) {
	if len(c[n]) == 0 {
		return util.P{}, false
	}
	var cur cond
	for _, cur = range c[n] {
		if cur.op == LOC {
			return cur.loc, true
		}
		if cur.op == DIF {
			p, ok := solve(cur.rel1)
			if !ok {
				return util.P{}, false
			}
			curP := util.P{X: p.X + cur.dif.X, Y: p.Y + cur.dif.Y}
			cur = cond{op: LOC, loc: curP}
			c[n][0] = cur
			changed = true
			return curP, true
		}
		if cur.op == BET {
			p, ok := solve(cur.rel1)
			if !ok {
				return util.P{}, false
			}
			q, ok := solve(cur.rel2)
			if !ok {
				return util.P{}, false
			}
			curP := util.P{X: (p.X + q.X) / 2, Y: (p.Y + q.Y) / 2}
			cur = cond{op: LOC, loc: curP}
			c[n][0] = cur
			changed = true
			return curP, true
		}
	}
	panic(fmt.Sprintf("op%q %q", cur.op, n))
}

func sort() {
	for k, v := range c {
		slices.SortFunc(v, func(c1, c2 cond) int {
			ops := cmp.Compare(c1.op, c2.op)
			if ops != 0 {
				return ops
			}
			if c1.op == BET {
				return cmp.Compare(c1.rel1, c2.rel1)
			}
			return 0
		})
		j := 1
		i := 0
		for j < len(v) {
			if v[i] != v[j] {
				i++
				if i != j {
					v[i] = v[j]
				}
			}
			j++
		}
		c[k] = v[:i+1]
	}
}

func parse(in string) {
	lines := strings.Split(strings.TrimRight(in, "\n"), "\n")
	c = make(map[string][]cond, len(lines))
	for _, line := range lines {
		sp := strings.Split(line, " ")
		name := sp[0]
		var cc cond
		switch sp[2] {
		case "at":
			loc := util.AsToIs(sp[3])
			cc = cond{op: LOC, loc: util.P{X: loc[0], Y: loc[1]}}
		case "between":
			l1, l2 := sp[3], sp[5]
			if l1 > l2 {
				l1, l2 = l2, l1
			}
			cc = cond{op: BET, rel1: l1, rel2: l2}
		default:
			loc := util.AsToIs(sp[2])
			cc = cond{op: DIF, dif: util.P{X: loc[0], Y: loc[1]}, rel1: sp[4]}
		}
		c[name] = append(c[name], cc)
	}
	sort()
}

func part1(in string) string {
	parse(in)
	p, ok := solve("SHOVEL")
	if ok {
		return fmt.Sprintf("%d,%d", p.X, p.Y)
	}
	return "FAILED"
}

func optimizeDP() {
	for {
		cnt := 0
		for k, v := range c {
			if len(v) >= 2 && v[0].op == LOC && v[1].op == DIF {
				l, d := v[0], v[1]
				np := cond{op: LOC, loc: util.P{X: l.loc.X - d.dif.X, Y: l.loc.Y - d.dif.Y}}
				c[d.rel1] = append(c[d.rel1], np)
				c[k] = c[k][:1]
				fmt.Println("opt", k, c[k], ":", d.rel1, c[d.rel1])
				cnt++
			}
		}
		fmt.Println("resolved", cnt)
		if cnt == 0 {
			break
		}
		sort()
		if cnt > 0 {
			changed = true
		}
	}
}

func unused(s string) bool {
	for _, v := range c {
		for _, r := range v {
			if r.rel1 == s || r.rel2 == s {
				return false
			}
		}
	}
	return true
}

var same map[string]map[string]bool
var changed bool

func markSame(s1, s2 string) {
	if len(same[s1]) == 0 {
		same[s1] = make(map[string]bool)
	}
	if len(same[s2]) == 0 {
		same[s2] = make(map[string]bool)
	}
	same[s1][s2] = true
	same[s2][s1] = true
}

func unlinkDs() {
	cnt := 0
	for k, v := range c {
		if len(v) == 2 && v[0].op == DIF && v[1].op == DIF {
			d1, d2 := v[0], v[1]
			if d1.dif.X == d2.dif.X && d1.dif.Y == d2.dif.Y && unused(k) {
				markSame(d1.rel1, d2.rel1)
				delete(c, k)
				cnt++
			}
		}
	}
	sort()
	fmt.Println("unlinkedDs", cnt, len(same))
	for k, v := range same {
		if len(v) > 1 {
			fmt.Println(k, v)
		}
	}
	if cnt > 0 {
		changed = true
	}
}

func unlinkBs() {
	cnt := 0
	for k, v := range c {
		if len(v) == 2 && v[0].op == BET && v[1].op == BET {
			b1, b2 := v[0], v[1]
			if b1.rel1 == b2.rel1 {
				markSame(b1.rel2, b2.rel2)
				if unused(k) {
					delete(c, k)
					cnt++
				}
			}
			if b1.rel2 == b2.rel2 {
				markSame(b1.rel1, b2.rel1)
				if unused(k) {
					delete(c, k)
					cnt++
				}
			}
			if b1.rel1 == b2.rel2 {
				markSame(b1.rel2, b2.rel1)
				if unused(k) {
					delete(c, k)
					cnt++
				}
			}
			if b1.rel2 == b2.rel1 {
				markSame(b1.rel1, b2.rel2)
				if unused(k) {
					delete(c, k)
					cnt++
				}
			}
		}
	}
	sort()
	fmt.Println("unlinkedBs", cnt, len(same))
	for k, v := range same {
		if len(v) > 1 {
			fmt.Println(k, v)
		}
	}
	if cnt > 0 {
		changed = true
	}
}

func findBs() {
	// Betweens to nodes
	bets := make(map[string][]string)
	for k, v := range c {
		for _, x := range v {
			if x.op == BET {
				key := x.rel1 + "/" + x.rel2
				bets[key] = append(bets[key], k)
			}
		}
	}
	for k, v := range bets {
		if len(v) == 1 {
			delete(bets, k)
		}
	}
	fmt.Println("bets", bets)
	for _, v := range bets {
		for _, x := range v {
			for _, y := range v {
				if x != y {
					markSame(y, x)
				}
			}
		}
	}
}

func resolveSame() {
	fmt.Println("resolve same", same)
	for k, v := range same {
		if len(v) == 1 {
			var x string
			for x = range v {
				break
			}
			if k == x {
				delete(same, k)
				continue
			}
			if x > k {
				continue
			}
			var stash []cond
			// k is larger than x, replace all entries of x with k
			fmt.Println(x, "->", k)
			for l, lv := range c {
				if l == x {
					stash = lv
				}
			}
			if len(stash) > 0 {
				c[k] = append(c[k], stash...)
			}
			for _, lv := range c {
				for i := range lv {
					if lv[i].rel1 == x {
						lv[i].rel1 = k
					}
					if lv[i].rel2 == x {
						lv[i].rel2 = k
					}
				}
			}
			delete(same, x)
			delete(same[k], x)
			if len(same[k]) == 0 {
				delete(same, k)
			}
			delete(c, x)
			changed = true
		}
	}
	sort()
}

func resolveBt() {
	// A is between P and Q and A and P are it known resolves Q
	cnt := 0
	for _, v := range c {
		if v[0].op == LOC {
			for _, x := range v {
				if x.op == BET {
					p, q := x.rel1, x.rel2
					if len(c[p]) > 0 {
						l := c[p][0]
						if l.op == LOC && (len(c[x.rel2]) == 0 || c[x.rel2][0].op != LOC) {
							c[x.rel2] = append(c[x.rel2], cond{op: LOC, loc: util.P{X: 2*v[0].loc.X - l.loc.X, Y: 2*v[0].loc.Y - l.loc.Y}})
							cnt++
						}
					}
					if len(c[q]) > 0 {
						l := c[q][0]
						if l.op == LOC && (len(c[x.rel1]) == 0 || c[x.rel1][0].op != LOC) {
							c[x.rel1] = append(c[x.rel1], cond{op: LOC, loc: util.P{X: 2*v[0].loc.X - l.loc.X, Y: 2*v[0].loc.Y - l.loc.Y}})
							cnt++
						}
					}
				}
			}
		}
	}
	if cnt > 0 {
		fmt.Println("btws", cnt)
		changed = true
		sort()
	}
}

func solveAll() {
	for k := range c {
		solve(k)
	}
}

func _part2(_ string) string {
	var p util.P
	same = make(map[string]map[string]bool)
	changed = true
	n := 0
	for changed {
		sort()
		cnt, oth := 0, 0
		for _, v := range c {
			if v[0].op == LOC {
				cnt++
			} else {
				oth++
			}
		}
		fmt.Println("total solved:", cnt, "remains:", oth)

		n++
		if n > 20 {
			break
		}
		fmt.Println("pass", n)
		changed = false
		optimizeDP()
		unlinkDs()
		unlinkBs()
		findBs()
		resolveBt()
		resolveSame()
		if !changed {
			solveAll()
			if changed {
				fmt.Println("solved some")
			}
		}
	}

	x, ok := solve("X")
	if ok {
		fmt.Println("!!!", x)
		return fmt.Sprintf("%d,%d", p.X, p.Y)
	}

	fmt.Println(3)
	cnt := 0
	for k, v := range c {
		if len(v) == 3 {
			fmt.Println(k, v)
			cnt++
		}
	}
	fmt.Println("for 3:", cnt)
	cnt = 0
	fmt.Println(2)
	for k, v := range c {
		if len(v) == 2 {
			fmt.Println(k, v)
			cnt++
		}
	}
	fmt.Println("for 2:", cnt)
	cnt = 0
	for k, v := range c {
		if len(v) == 1 {
			fmt.Println(k, v)
			cnt++
		}
	}
	fmt.Println("for 1:", cnt)
	cnt = 0
	for k, v := range c {
		if len(v) > 3 {
			fmt.Println(k, v)
			cnt++
		}
	}
	fmt.Println("for >3:", cnt)
	fmt.Println("rules", len(c))
	return fmt.Sprintf("%d,%d", p.X, p.Y)
}

func part2_gaussian(in string) string {
	parse(in)
	n2i := make(map[string]int)
	n2i[""] = -1
	i := 0
	for k, v := range c {
		if _, ok := n2i[k]; !ok {
			n2i[k] = i
			i++
		}
		for _, x := range v {
			if _, ok := n2i[x.rel1]; !ok {
				n2i[x.rel1] = i
				i++
			}
			if _, ok := n2i[x.rel2]; !ok {
				n2i[x.rel2] = i
				i++
			}
		}
	}

	nr := func(i int) rational.Rational {
		if i == 0 {
			return rational.New(0, 0)
		}
		return rational.New(int64(i), 1)
	}

	pv := func(s string, i int) string {
		return fmt.Sprintf("%s%d", s, i)
	}
	var eqs [][]rational.Rational
	for k, v := range c {
		for _, x := range v {
			ex := make([]rational.Rational, 2*len(n2i)+1)
			ey := make([]rational.Rational, 2*len(n2i)+1)
			fmt.Println(k, x)
			switch x.op {
			case LOC:
				ex[2*n2i[k]] = nr(1)
				ex[2*len(n2i)] = nr(x.loc.X)
				fmt.Println(pv("x", n2i[k]), "=", x.loc.X)

				ey[2*n2i[k]+1] = nr(1)
				ey[2*len(n2i)] = nr(x.loc.Y)
				fmt.Println(pv("y", n2i[k]), "=", x.loc.Y)
			case DIF:
				ex[2*n2i[k]] = nr(1)
				ex[2*n2i[x.rel1]] = nr(-1)
				ex[2*len(n2i)] = nr(x.dif.X)
				fmt.Println(pv("x", n2i[k]), "-", pv("x", n2i[x.rel1]), "=", x.dif.X)

				ey[2*n2i[k]+1] = nr(1)
				ey[2*n2i[x.rel1]+1] = nr(-1)
				ey[2*len(n2i)] = nr(x.dif.Y)
				fmt.Println(pv("y", n2i[k]), "-", pv("y", n2i[x.rel1]), "=", x.dif.Y)
			case BET:
				ex[2*n2i[k]] = nr(2)
				ex[2*n2i[x.rel1]] = nr(-1)
				ex[2*n2i[x.rel2]] = nr(-1)
				fmt.Println("2 *", pv("x", n2i[k]), "-", pv("x", n2i[x.rel1]), "-", pv("x", n2i[x.rel2]), "=0")

				ey[2*n2i[k]+1] = nr(2)
				ey[2*n2i[x.rel1]+1] = nr(-1)
				ey[2*n2i[x.rel2]+1] = nr(-1)
				fmt.Println("2 *", pv("y", n2i[k]), "-", pv("y", n2i[x.rel1]), "-", pv("y", n2i[x.rel2]), "=0")
			}

			eqs = append(eqs, ex, ey)
		}
	}

	fmt.Println("eqs", len(eqs))
	for _, x := range eqs {
		fmt.Println(x)
	}

	res, err := gaussian.SolveGaussian(eqs, true)
	if err != nil {
		panic(err)
	}

	fmt.Println(2 * n2i["X"])
	for i, v := range res {
		if i == 2*n2i["X"] || i == 2*n2i["X"]+1 {
			fmt.Println("**", v)
		} else {
			fmt.Println(v)
		}
	}

	return ""
}

func part2(in string) string {
	parse(in)

	same = make(map[string]map[string]bool)
	changed = true
	n := 0
	for changed {
		sort()
		n++
		if n > 20 {
			break
		}
		fmt.Println("pass", n)
		changed = false
		optimizeDP()
		unlinkDs()
		unlinkBs()
		findBs()
	}

	n2i := make(map[string]int)
	n2i[""] = -1
	i := 0
	for k, v := range c {
		if _, ok := n2i[k]; !ok {
			n2i[k] = i
			i++
		}
		for _, x := range v {
			if _, ok := n2i[x.rel1]; !ok {
				n2i[x.rel1] = i
				i++
			}
			if _, ok := n2i[x.rel2]; !ok {
				n2i[x.rel2] = i
				i++
			}
		}
	}

	nr := func(i int) float64 {
		return float64(i)
	}
	var eqs [][]float64
	var res []float64
	for k, v := range c {
		for _, x := range v {
			ex := make([]float64, 2*len(n2i))
			ey := make([]float64, 2*len(n2i))
			var vx, vy float64
			switch x.op {
			case LOC:
				ex[2*n2i[k]] = nr(1)
				vx = nr(x.loc.X)

				ey[2*n2i[k]+1] = nr(1)
				vy = nr(x.loc.Y)
			case DIF:
				ex[2*n2i[k]] = nr(1)
				ex[2*n2i[x.rel1]] = nr(-1)
				vx = nr(x.dif.X)

				ey[2*n2i[k]+1] = nr(1)
				ey[2*n2i[x.rel1]+1] = nr(-1)
				vy = nr(x.dif.Y)
			case BET:
				ex[2*n2i[k]] = nr(2)
				ex[2*n2i[x.rel1]] = nr(-1)
				ex[2*n2i[x.rel2]] = nr(-1)

				ey[2*n2i[k]+1] = nr(2)
				ey[2*n2i[x.rel1]+1] = nr(-1)
				ey[2*n2i[x.rel2]+1] = nr(-1)
			}

			if k == "X" {
				fmt.Println(ex)
				fmt.Println(ey)
			}
			eqs = append(eqs, ex, ey)
			res = append(res, vx, vy)
		}
	}

	fmt.Println("eqs", len(eqs))
	var eqc []float64
	for i, x := range eqs {
		fmt.Println(x, "=", res[i])
		eqc = append(eqc, x...)
	}

	a := mat.NewDense(len(eqs), len(eqs[0]), eqc)
	b := mat.NewVecDense(len(res), res)

	var x mat.VecDense
	err := x.SolveVec(a, b)
	if err != nil {
		panic("failed to solve system")
	}
	fmt.Printf("x = %.2f, y = %.2f\n", x.AtVec(2*n2i["X"]), x.AtVec(2*n2i["X"]+1))

	return fmt.Sprintf("%.0f,%.0f", x.AtVec(2*n2i["X"]), x.AtVec(2*n2i["X"]+1))
}
