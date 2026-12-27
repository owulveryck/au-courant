//go:build unix

package gitshare

import (
	"context"
	"os"
	"os/exec"
	"syscall"
	"time"
)

// Pace is how often Run works, and when it stops.
type Pace struct {
	Every time.Duration // between two rounds
	Idle  time.Duration // without a sign of any session
}

// Usual suits people who work together, without tiring the server.
var Usual = Pace{Every: 10 * time.Second, Idle: 5 * time.Minute}

const (
	tick   = 500 * time.Millisecond
	limit  = 30 * time.Second // of one round
	rarest = time.Minute      // between two tries when it fails
)

// Run shares until no session gives a sign any more. Only one runs at a time.
func (s Share) Run(ctx context.Context, p Pace) error {
	short, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	release, err := s.lock(short, "share-run.lock")
	if err != nil {
		return nil // another one is at work
	}
	defer release()
	wait := p.Every
	var last time.Time
	for {
		sign, err := os.Stat(s.path("share.json"))
		if err != nil || time.Since(sign.ModTime()) > p.Idle {
			return nil // off, or nobody is there
		}
		hurry := os.Remove(s.path("share-now")) == nil
		if hurry || time.Since(last) >= wait {
			round, cancel := context.WithTimeout(ctx, limit)
			err := s.Round(round)
			cancel()
			if last = time.Now(); err != nil {
				wait = min(2*wait, max(rarest, p.Every))
			} else {
				wait = p.Every
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(min(tick, p.Every)):
		}
	}
}

// Wake makes sure that a process running "au-courant share run" is at work, and
// that it works at once if there is a hurry. It does nothing if the sharing is
// off.
func (s Share) Wake(hurry bool) error {
	now := time.Now()
	if err := os.Chtimes(s.path("share.json"), now, now); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if hurry {
		if err := os.WriteFile(s.path("share-now"), nil, 0o600); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(s.path("share-run.lock"), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	f.Close()
	if err != nil {
		return nil // at work
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(self, "share", "run", s.Dir)
	cmd.Dir = s.Dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // it outlives the hook
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
