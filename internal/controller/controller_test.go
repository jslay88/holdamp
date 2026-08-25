package controller

import "testing"

type fakePlayer struct {
	playing bool
	playErr error
	stopErr error
	statErr error
	plays   int
	stops   int
}

func (f *fakePlayer) Playing() (bool, error) { return f.playing, f.statErr }
func (f *fakePlayer) Play() error {
	if f.playErr != nil {
		return f.playErr
	}
	f.plays++
	f.playing = true
	return nil
}
func (f *fakePlayer) Stop() error {
	if f.stopErr != nil {
		return f.stopErr
	}
	f.stops++
	f.playing = false
	return nil
}

func TestStartPlaysWhenIdle(t *testing.T) {
	p := &fakePlayer{}
	c := New(p, "")
	snap := c.Start()
	if !snap.Owned || p.plays != 1 || snap.Working != 1 {
		t.Fatalf("snap=%+v plays=%d", snap, p.plays)
	}
}

func TestStartLeavesUsersMusicAlone(t *testing.T) {
	p := &fakePlayer{playing: true}
	c := New(p, "")
	snap := c.Start()
	if snap.Owned || p.plays != 0 {
		t.Fatalf("should not take ownership of existing playback: %+v plays=%d", snap, p.plays)
	}
	c.Stop()
	if p.stops != 0 {
		t.Fatalf("stopped music we did not start")
	}
}

func TestStopReleasesOwnedPlayback(t *testing.T) {
	p := &fakePlayer{}
	c := New(p, "")
	c.Start()
	snap := c.Stop()
	if snap.Owned || snap.Working != 0 || p.stops != 1 {
		t.Fatalf("snap=%+v stops=%d", snap, p.stops)
	}
}

func TestRefcountKeepsMusicUntilLastStop(t *testing.T) {
	p := &fakePlayer{}
	c := New(p, "")
	c.Start()
	c.Start()
	c.Stop()
	if p.stops != 0 || !c.Status().Owned {
		t.Fatalf("stopped while another session still working")
	}
	c.Stop()
	if p.stops != 1 {
		t.Fatalf("stops=%d", p.stops)
	}
}

func TestDisabledStartDoesNotPlay(t *testing.T) {
	p := &fakePlayer{}
	c := New(p, "")
	c.SetEnabled(false)
	c.Start()
	if p.plays != 0 {
		t.Fatalf("played while disabled")
	}
}

func TestDisableStopsOwnedMusicImmediately(t *testing.T) {
	p := &fakePlayer{}
	c := New(p, "")
	c.Start()
	c.SetEnabled(false)
	if p.stops != 1 || c.Status().Owned {
		t.Fatalf("disable should drop owned playback, stops=%d owned=%v", p.stops, c.Status().Owned)
	}
}

func TestEnableWhileWorkingStartsIfIdle(t *testing.T) {
	p := &fakePlayer{}
	c := New(p, "")
	c.SetEnabled(false)
	c.Start()
	snap := c.SetEnabled(true)
	if !snap.Owned || p.plays != 1 {
		t.Fatalf("enable mid-session should start: %+v plays=%d", snap, p.plays)
	}
}

func TestStopWithoutStartIsNoop(t *testing.T) {
	p := &fakePlayer{}
	c := New(p, "")
	c.Stop()
	if p.stops != 0 || c.Status().Working != 0 {
		t.Fatalf("unexpected stop: %+v stops=%d", c.Status(), p.stops)
	}
}

func TestShutdownStopsOwned(t *testing.T) {
	p := &fakePlayer{}
	c := New(p, "")
	c.Start()
	c.Shutdown()
	if p.stops != 1 {
		t.Fatalf("shutdown should stop owned playback")
	}
}
