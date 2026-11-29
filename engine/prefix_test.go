package engine

import (
	"bytes"
	"sync"
	"testing"
)

func TestPrefixWriter(t *testing.T) {
	var buf bytes.Buffer
	var mu sync.Mutex
	w := NewPrefixWriter(&buf, "api", -1, &mu)
	w.Write([]byte("one\ntw"))
	w.Write([]byte("o\r\nthree"))
	if buf.String() != "[api] one\n[api] two\n" {
		t.Fatalf("%q", buf.String())
	}
	w.Flush()
	if buf.String() != "[api] one\n[api] two\n[api] three\n" {
		t.Fatalf("%q", buf.String())
	}
	w.Flush()
	if bytes.Count(buf.Bytes(), []byte("three")) != 1 {
		t.Fatal("double flush")
	}
}
