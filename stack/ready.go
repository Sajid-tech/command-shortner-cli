package stack

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/ui"
)

func (s *Stack) waitReady(ctx context.Context, name string, procs []*running) error {
	svc := s.Services[name]
	if svc.Port == 0 {
		time.Sleep(time.Second)
		return nil
	}
	fmt.Fprintln(ui.ErrOut, ui.Dim.Render(fmt.Sprintf("… waiting for %s on port %d", name, svc.Port)))
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(svc.Port)), 500*time.Millisecond)
		if err == nil {
			conn.Close()
			fmt.Fprintln(ui.ErrOut, ui.Green.Render(fmt.Sprintf("✔ %s is ready on port %d", name, svc.Port)))
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
	return fmt.Errorf("%s did not open port %d within 90s", name, svc.Port)
}
