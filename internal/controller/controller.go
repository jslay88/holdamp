package controller

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type Player interface {
	Playing() (bool, error)
	Play() error
	Stop() error
}

type Snapshot struct {
	Enabled bool `json:"enabled"`
	Working int  `json:"working"`
	Owned   bool `json:"owned"`
	Playing bool `json:"playing"`
}

type persisted struct {
	Enabled bool `json:"enabled"`
	Owned   bool `json:"owned"`
}

type Controller struct {
	mu       sync.Mutex
	player   Player
	path     string
	enabled  bool
	owned    bool
	working  int
	onChange func(Snapshot)
}

func New(player Player, statePath string) *Controller {
	return &Controller{
		player:  player,
		path:    statePath,
		enabled: true,
	}
}

func (c *Controller) SetOnChange(fn func(Snapshot)) {
	c.mu.Lock()
	c.onChange = fn
	c.mu.Unlock()
}

func (c *Controller) Load() error {
	data, err := os.ReadFile(c.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	var p persisted
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}

	c.mu.Lock()
	c.enabled = p.Enabled
	c.owned = false
	if p.Owned {
		if playing, playErr := c.player.Playing(); playErr == nil && playing {
			c.owned = true
		}
	}
	snap, fn := c.finishLocked()
	c.mu.Unlock()
	emit(fn, snap)
	return nil
}

func (c *Controller) Start() Snapshot {
	c.mu.Lock()
	c.working++
	c.syncLocked()
	snap, fn := c.finishLocked()
	c.mu.Unlock()
	emit(fn, snap)
	return snap
}

func (c *Controller) Stop() Snapshot {
	c.mu.Lock()
	if c.working > 0 {
		c.working--
	}
	if c.working == 0 && c.owned {
		_ = c.player.Stop()
		c.owned = false
		_ = c.saveLocked()
	}
	snap, fn := c.finishLocked()
	c.mu.Unlock()
	emit(fn, snap)
	return snap
}

func (c *Controller) SetEnabled(enabled bool) Snapshot {
	c.mu.Lock()
	c.enabled = enabled
	c.syncLocked()
	_ = c.saveLocked()
	snap, fn := c.finishLocked()
	c.mu.Unlock()
	emit(fn, snap)
	return snap
}

func (c *Controller) Toggle() Snapshot {
	c.mu.Lock()
	next := !c.enabled
	c.mu.Unlock()
	return c.SetEnabled(next)
}

func (c *Controller) Status() Snapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.snapshotLocked()
}

func (c *Controller) Shutdown() {
	c.mu.Lock()
	if c.owned {
		_ = c.player.Stop()
		c.owned = false
		_ = c.saveLocked()
	}
	c.mu.Unlock()
}

func (c *Controller) syncLocked() {
	if !c.enabled {
		if c.owned {
			_ = c.player.Stop()
			c.owned = false
			_ = c.saveLocked()
		}
		return
	}
	if c.working == 0 || c.owned {
		return
	}
	playing, err := c.player.Playing()
	if err != nil || playing {
		return
	}
	if err := c.player.Play(); err != nil {
		return
	}
	c.owned = true
	_ = c.saveLocked()
}

func (c *Controller) snapshotLocked() Snapshot {
	playing := false
	if p, err := c.player.Playing(); err == nil {
		playing = p
	}
	return Snapshot{
		Enabled: c.enabled,
		Working: c.working,
		Owned:   c.owned,
		Playing: playing,
	}
}

func (c *Controller) finishLocked() (Snapshot, func(Snapshot)) {
	return c.snapshotLocked(), c.onChange
}

func (c *Controller) saveLocked() error {
	if c.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(c.path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(persisted{Enabled: c.enabled, Owned: c.owned}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(c.path, data, 0o600)
}

func emit(fn func(Snapshot), snap Snapshot) {
	if fn != nil {
		fn(snap)
	}
}
