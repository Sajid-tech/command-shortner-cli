package update

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/checks"
	"github.com/Sajid-tech/command-shortner-cli/storage"
)

const Interval = 24 * time.Hour

var RegistryURL = "https://registry.npmjs.org/command-shortner/latest"

type Checker struct {
	Current string
	Timeout time.Duration
}

func (c Checker) Due(st *storage.State) bool {
	return time.Since(st.LastUpdateCheck) >= Interval
}

func (c Checker) Check(st *storage.State) (string, bool) {
	st.LastUpdateCheck = time.Now()
	latest := c.Fetch()
	if latest != "" {
		st.LatestVersion = latest
	}
	_ = st.Save()
	return latest, latest != "" && checks.Compare(latest, c.Current) > 0
}

func (c Checker) Fetch() string {
	timeout := c.Timeout
	if timeout == 0 {
		timeout = 1500 * time.Millisecond
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, RegistryURL, nil)
	if err != nil {
		return ""
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	var body struct {
		Version string `json:"version"`
	}
	if json.NewDecoder(resp.Body).Decode(&body) != nil {
		return ""
	}
	return body.Version
}
