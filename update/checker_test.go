package update

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/storage"
)

func fakeRegistry(t *testing.T, body string, status int) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	old := RegistryURL
	RegistryURL = srv.URL
	t.Cleanup(func() { RegistryURL = old })
}

func TestCheckFindsNewerVersion(t *testing.T) {
	t.Setenv("BOOST_HOME", t.TempDir())
	fakeRegistry(t, `{"version":"3.1.0"}`, 200)
	st := storage.LoadState()
	c := Checker{Current: "3.0.0"}
	if !c.Due(st) {
		t.Fatal("first check is due")
	}
	latest, newer := c.Check(st)
	if latest != "3.1.0" || !newer || st.LatestVersion != "3.1.0" {
		t.Fatal(latest, newer)
	}
	if c.Due(st) {
		t.Fatal("only once a day")
	}
	if storage.LoadState().LastUpdateCheck.IsZero() {
		t.Fatal("check time must be saved")
	}
}

func TestCheckIgnoresOlderAndErrors(t *testing.T) {
	t.Setenv("BOOST_HOME", t.TempDir())
	fakeRegistry(t, `{"version":"2.3.1"}`, 200)
	if _, newer := (Checker{Current: "3.0.0"}).Check(storage.LoadState()); newer {
		t.Fatal("older npm version must not show an update")
	}
	fakeRegistry(t, `oops`, 500)
	if v := (Checker{Current: "3.0.0", Timeout: time.Second}).Fetch(); v != "" {
		t.Fatal(v)
	}
}
