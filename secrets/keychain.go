package secrets

import (
	"errors"
	"fmt"
	"os"

	"github.com/zalando/go-keyring"
)

const service = "boost-cli"

var ErrNotFound = errors.New("secret not found")

type Backend interface {
	Set(service, name, value string) error
	Get(service, name string) (string, error)
	Delete(service, name string) error
}

type osKeychain struct{}

func (osKeychain) Set(s, n, v string) error        { return keyring.Set(s, n, v) }
func (osKeychain) Get(s, n string) (string, error) { return keyring.Get(s, n) }
func (osKeychain) Delete(s, n string) error        { return keyring.Delete(s, n) }

var store Backend = osKeychain{}

func UseBackend(b Backend) func() {
	prev := store
	store = b
	return func() { store = prev }
}

func notFound(err error) bool {
	return errors.Is(err, keyring.ErrNotFound) || errors.Is(err, ErrNotFound)
}

func Set(name, value string) error {
	if err := store.Set(service, name, value); err != nil {
		return fmt.Errorf("could not save to your OS keychain: %w", err)
	}
	return nil
}

func Get(name string) (string, error) {
	v, err := store.Get(service, name)
	if err == nil {
		return v, nil
	}
	if env := os.Getenv(name); env != "" {
		return env, nil
	}
	if notFound(err) {
		return "", fmt.Errorf("%w: %s (save it with: boost secret set %s)", ErrNotFound, name, name)
	}
	return "", fmt.Errorf("could not read %s from your OS keychain: %w (you can also set the %s environment variable)", name, err, name)
}

func Delete(name string) error {
	err := store.Delete(service, name)
	if notFound(err) {
		return fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	return err
}

func Resolve(names []string) (map[string]string, error) {
	out := map[string]string{}
	for _, n := range names {
		v, err := Get(n)
		if err != nil {
			return nil, err
		}
		out[n] = v
	}
	return out, nil
}

func MaskValue(v string) string {
	masked := "••••••••"
	if len(v) > 8 {
		return v[:2] + masked + v[len(v)-2:]
	}
	return masked
}

type MemoryBackend map[string]string

func (m MemoryBackend) Set(s, n, v string) error { m[s+"/"+n] = v; return nil }
func (m MemoryBackend) Get(s, n string) (string, error) {
	if v, ok := m[s+"/"+n]; ok {
		return v, nil
	}
	return "", ErrNotFound
}
func (m MemoryBackend) Delete(s, n string) error {
	if _, ok := m[s+"/"+n]; !ok {
		return ErrNotFound
	}
	delete(m, s+"/"+n)
	return nil
}
