package fuzzy

import "strings"

func Distance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(rb)]
}

func limitFor(candidate string) int {
	switch n := len([]rune(candidate)); {
	case n < 4:
		return 1
	case n < 7:
		return 2
	default:
		return 3
	}
}

func Match(input string, candidates []string) (string, int, bool) {
	input = strings.ToLower(input)
	best, bestDist := "", 1<<30
	for _, c := range candidates {
		d := Distance(input, strings.ToLower(c))
		if d <= limitFor(c) && d < bestDist {
			best, bestDist = c, d
		}
	}
	return best, bestDist, best != ""
}

func Best(input string, candidates []string) (string, bool) {
	best, _, ok := Match(input, candidates)
	return best, ok
}
