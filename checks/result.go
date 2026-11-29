package checks

type Result struct {
	Name   string
	OK     bool
	Detail string
}

func Failed(results []Result) []Result {
	var out []Result
	for _, r := range results {
		if !r.OK {
			out = append(out, r)
		}
	}
	return out
}
