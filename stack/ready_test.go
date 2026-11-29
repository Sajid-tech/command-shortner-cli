package stack

import (
	"context"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestWaitReadyOnPort(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skip("cannot listen")
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	s := newStack(t, "stack:\n  db:\n    run: x\n    port: "+strconv.Itoa(port)+"\n")
	start := time.Now()
	if err := s.waitReady(context.Background(), "db", nil); err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > 3*time.Second {
		t.Fatal("too slow")
	}
}

func TestWaitReadyCancelled(t *testing.T) {
	s := newStack(t, "stack:\n  db:\n    run: x\n    port: 1\n")
	ctx, cancel := context.WithTimeout(context.Background(), 700*time.Millisecond)
	defer cancel()
	err := s.waitReady(ctx, "db", nil)
	if err == nil || !strings.Contains(err.Error(), "deadline") {
		t.Fatal(err)
	}
}
