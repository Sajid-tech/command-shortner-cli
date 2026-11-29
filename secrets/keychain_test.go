package secrets

import (
	"errors"
	"strings"
	"testing"
)

func TestSecretsRoundTrip(t *testing.T) {
	defer UseBackend(MemoryBackend{})()
	if err := Set("TOKEN", "abc123"); err != nil {
		t.Fatal(err)
	}
	if v, err := Get("TOKEN"); err != nil || v != "abc123" {
		t.Fatal(v, err)
	}
	vals, err := Resolve([]string{"TOKEN"})
	if err != nil || vals["TOKEN"] != "abc123" {
		t.Fatal(err)
	}
	if err := Delete("TOKEN"); err != nil {
		t.Fatal(err)
	}
	if err := Delete("TOKEN"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}

func TestEnvFallback(t *testing.T) {
	defer UseBackend(MemoryBackend{})()
	t.Setenv("BOOST_CI_SECRET", "from-env")
	if v, err := Get("BOOST_CI_SECRET"); err != nil || v != "from-env" {
		t.Fatal(v, err)
	}
	_, err := Get("BOOST_MISSING_SECRET_XYZ")
	if !errors.Is(err, ErrNotFound) || !strings.Contains(err.Error(), "boost secret set BOOST_MISSING_SECRET_XYZ") {
		t.Fatal(err)
	}
	if _, err := Resolve([]string{"BOOST_MISSING_SECRET_XYZ"}); err == nil {
		t.Fatal("resolve should fail")
	}
}

type brokenBackend struct{}

func (brokenBackend) Set(s, n, v string) error        { return errors.New("no dbus") }
func (brokenBackend) Get(s, n string) (string, error) { return "", errors.New("no dbus") }
func (brokenBackend) Delete(s, n string) error        { return errors.New("no dbus") }

func TestBrokenKeychain(t *testing.T) {
	defer UseBackend(brokenBackend{})()
	if err := Set("X", "y"); err == nil || !strings.Contains(err.Error(), "keychain") {
		t.Fatal(err)
	}
	if _, err := Get("BOOST_X_NOT_SET"); err == nil || !strings.Contains(err.Error(), "environment variable") {
		t.Fatal(err)
	}
}

func TestMaskValue(t *testing.T) {
	if MaskValue("short") != "••••••••" || MaskValue("abcdefghijk") != "ab••••••••jk" {
		t.Fatal("mask")
	}
}
