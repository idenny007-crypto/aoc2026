package util

func Intersect(a, b map[int]bool) map[int]bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	r := make(map[int]bool)
	for x := range a {
		if b[x] {
			r[x] = true
		}
	}
	return r
}
