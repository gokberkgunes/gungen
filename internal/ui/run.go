package ui

import (
	"context"
	"errors"
	"io"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/gokberkgunes/belgi/term"
	"golang.org/x/sys/unix"

	"gungen/internal/config"
	"gungen/internal/state"
)

// Run starts the terminal UI with the given database path or the default path if empty.
func Run(data string) (err error) {
	if data == "" {
		data, err = state.DefaultPath()
		if err != nil {
			return err
		}
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stopSignals := signal.NotifyContext(context.Background(),
		syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT, syscall.SIGQUIT)
	defer stopSignals()
	suspendSignals := make(chan os.Signal, 1)
	signal.Notify(suspendSignals, syscall.SIGTSTP)
	defer signal.Stop(suspendSignals)
	screen, err := term.OpenContext(ctx)
	if errors.Is(err, context.Canceled) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, screen.Close()) }()
	s, items, err := state.Open(data)
	if err != nil {
		return err
	}
	defer s.Close()

	suspend := func() error {
		return screen.Suspend(stop)
	}
	a := newApp(s, items)
	a.cfg = cfg
	for {
		w, h := screen.Size()
		frame := a.draw(w, h)
		start := time.Now()
		if _, err := screen.Draw(frame, 0); err != nil {
			if errors.Is(err, context.Canceled) {
				return nil
			}
			return err
		}
		if time.Since(start) > 500*time.Millisecond {
			if err := screen.DiscardInput(); err != nil {
				if errors.Is(err, context.Canceled) || errors.Is(err, io.EOF) {
					return nil
				}
				return err
			}
			a.say("Keys typed while the screen was stuck were ignored")
			continue
		}
	events:
		for {
			select {
			case <-ctx.Done():
				return nil
			case <-suspendSignals:
				if err := suspend(); err != nil {
					return err
				}
				break events
			default:
			}
			event, err := screen.Next(250 * time.Millisecond)
			if errors.Is(err, io.EOF) {
				return nil
			}
			if err != nil {
				return err
			}
			if now := todayDate(); !now.Equal(a.today) {
				a.today = now
				if event.Kind == term.EventTimeout {
					break
				}
			}
			switch event.Kind {
			case term.EventTimeout:
				continue
			case term.EventFocusIn:
				a.focused = true
			case term.EventFocusOut:
				a.focused = false
			case term.EventPaste:
				a.paste(event.Text)
			case term.EventKey:
				if event.Text == "ctrl-z" {
					if err := suspend(); err != nil {
						return err
					}
				} else if a.key(event.Text) {
					return nil
				}
			}
			break
		}
	}
}

func stop() error {
	// Deliver SIGSTOP to this thread so the terminal cannot reenter raw
	// mode while a different thread is still processing the stop signal.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	return unix.Tgkill(os.Getpid(), unix.Gettid(), unix.SIGSTOP)
}
