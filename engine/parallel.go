package engine

import (
	"bytes"
	"context"
	"sync"
)

func (r *Runner) runParallel(ctx context.Context, names []string, req Request, retry int) ([]int, error) {
	codes := make([]int, len(names))
	errs := make([]error, len(names))
	var wg sync.WaitGroup
	var mu sync.Mutex
	writers := make([]*PrefixWriter, len(names))
	for i, name := range names {
		writers[i] = NewPrefixWriter(req.stdout(), name, i, &mu)
		wg.Add(1)
		go func(i int, name string) {
			defer wg.Done()
			sub := req
			sub.Stdout = writers[i]
			sub.Stderr = writers[i]
			sub.Stdin = bytes.NewReader(nil)
			sub.Silent = true
			sub.prefilled = true
			sub.Values = make(map[string]string, len(req.Values))
			for k, v := range req.Values {
				sub.Values[k] = v
			}
			codes[i], errs[i] = r.runStepWithRetry(ctx, name, sub, retry)
			writers[i].Flush()
		}(i, name)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return codes, err
		}
	}
	return codes, nil
}
