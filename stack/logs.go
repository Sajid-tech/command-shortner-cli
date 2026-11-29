package stack

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"
)

func (s *Stack) Logs(ctx context.Context, name string, follow bool, w io.Writer) error {
	f, err := os.Open(s.LogPath(name))
	if err != nil {
		return fmt.Errorf("no logs for %s yet", name)
	}
	defer f.Close()
	if _, err := io.Copy(w, f); err != nil {
		return err
	}
	if !follow {
		return nil
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	defer signal.Stop(sig)
	buf := make([]byte, 32*1024)
	for {
		n, err := f.Read(buf)
		if n > 0 {
			w.Write(buf[:n])
		}
		if err == io.EOF {
			select {
			case <-sig:
				return nil
			case <-ctx.Done():
				return nil
			case <-time.After(300 * time.Millisecond):
			}
			continue
		}
		if err != nil {
			return err
		}
	}
}
