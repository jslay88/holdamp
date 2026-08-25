package cliamp

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

type Player struct {
	LookPath      func(string) (string, error)
	Run           func(name string, args ...string) (string, error)
	StartDetached func(name string, args ...string) error
	SockPath      func() string
	Now           func() time.Time
	Sleep         func(time.Duration)
}

func New() *Player {
	return &Player{
		LookPath: exec.LookPath,
		Run: func(name string, args ...string) (string, error) {
			cmd := exec.Command(name, args...)
			out, err := cmd.CombinedOutput()
			return string(out), err
		},
		StartDetached: func(name string, args ...string) error {
			cmd := exec.Command(name, args...)
			cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
			cmd.Stdin = nil
			cmd.Stdout = nil
			cmd.Stderr = nil
			return cmd.Start()
		},
		SockPath: defaultSockPath,
		Now:      time.Now,
		Sleep:    time.Sleep,
	}
}

func defaultSockPath() string {
	if dir, err := os.UserConfigDir(); err == nil && dir != "" {
		return filepath.Join(dir, "cliamp", "cliamp.sock")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "cliamp", "cliamp.sock")
}

func (p *Player) Playing() (bool, error) {
	if err := p.ensure(); err != nil {
		return false, err
	}
	out, err := p.Run("cliamp", "status")
	if err != nil {
		return false, fmt.Errorf("cliamp status: %w: %s", err, strings.TrimSpace(out))
	}
	for line := range strings.SplitSeq(out, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToLower(line), "state:") {
			state := strings.TrimSpace(line[len("State:"):])
			return strings.EqualFold(state, "playing"), nil
		}
	}
	return false, fmt.Errorf("cliamp status: missing state")
}

func (p *Player) Play() error {
	if err := p.ensure(); err != nil {
		return err
	}
	out, err := p.Run("cliamp", "play")
	if err != nil {
		return fmt.Errorf("cliamp play: %w: %s", err, strings.TrimSpace(out))
	}
	return nil
}

func (p *Player) Stop() error {
	if err := p.ensure(); err != nil {
		return err
	}
	out, err := p.Run("cliamp", "stop")
	if err != nil {
		return fmt.Errorf("cliamp stop: %w: %s", err, strings.TrimSpace(out))
	}
	return nil
}

func (p *Player) ensure() error {
	if _, err := p.LookPath("cliamp"); err != nil {
		return fmt.Errorf("cliamp is not on PATH")
	}
	if sockReady(p.SockPath()) {
		return nil
	}
	if err := p.StartDetached("cliamp", "-d"); err != nil {
		return fmt.Errorf("start cliamp daemon: %w", err)
	}
	deadline := p.Now().Add(2 * time.Second)
	for p.Now().Before(deadline) {
		if sockReady(p.SockPath()) {
			return nil
		}
		p.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("cliamp daemon did not create %s", p.SockPath())
}

func sockReady(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeSocket != 0
}
