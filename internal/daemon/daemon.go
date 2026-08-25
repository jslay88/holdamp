package daemon

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/gogpu/systray"

	"holdamp/internal/cliamp"
	"holdamp/internal/controller"
	"holdamp/internal/icon"
	"holdamp/internal/ipc"
	"holdamp/internal/paths"
)

func Run() error {
	if err := os.MkdirAll(paths.ConfigDir(), 0o700); err != nil {
		return err
	}
	logf, err := os.OpenFile(paths.LogFile(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err == nil {
		defer logf.Close()
		log.SetOutput(io.MultiWriter(os.Stderr, logf))
	}
	log.SetPrefix("holdamp: ")
	log.SetFlags(log.LstdFlags)

	if ipc.Alive() {
		return fmt.Errorf("already running")
	}

	ctrl := controller.New(cliamp.New(), paths.StateFile())
	if err := ctrl.Load(); err != nil {
		log.Printf("load state: %v", err)
	}

	ln, err := ipc.Listen()
	if err != nil {
		return err
	}

	tray := systray.New()
	var once sync.Once
	quit := func() {
		once.Do(func() {
			log.Printf("shutting down")
			ctrl.Shutdown()
			_ = ln.Close()
			_ = os.Remove(paths.Socket())
			tray.Remove()
			os.Exit(0)
		})
	}

	menu := systray.NewMenu()
	statusItem := menu.Add("Agent: idle", func() {})
	statusItem.SetDisabled(true)
	var enabledItem *systray.MenuItem
	enabledItem = menu.AddCheckbox("Play waiting music", ctrl.Status().Enabled, func() {
		enabledItem.SetChecked(ctrl.Toggle().Enabled)
	})
	menu.AddSeparator()
	menu.Add("Quit", quit)

	apply := func(snap controller.Snapshot) {
		enabledItem.SetChecked(snap.Enabled)
		statusItem.SetLabel(statusLabel(snap))
		switch {
		case !snap.Enabled:
			tray.SetIcon(icon.Disabled())
		case snap.Owned:
			tray.SetIcon(icon.Playing())
		default:
			tray.SetIcon(icon.Enabled())
		}
		tray.SetTooltip(tooltip(snap))
	}

	ctrl.SetOnChange(func(snap controller.Snapshot) {
		log.Printf("enabled=%v working=%d owned=%v playing=%v", snap.Enabled, snap.Working, snap.Owned, snap.Playing)
		apply(snap)
	})
	apply(ctrl.Status())
	tray.SetTooltip("holdamp").SetMenu(menu)
	tray.OnClick(func() { ctrl.Toggle() })
	tray.Show()

	go serve(ln, ctrl, quit)
	go func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
		<-ch
		quit()
	}()

	log.Printf("listening on %s", paths.Socket())
	return tray.Run()
}

func serve(ln net.Listener, ctrl *controller.Controller, quit func()) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go handle(conn, ctrl, quit)
	}
}

func handle(conn net.Conn, ctrl *controller.Controller, quit func()) {
	defer conn.Close()
	var req ipc.Request
	if err := json.NewDecoder(conn).Decode(&req); err != nil {
		return
	}
	resp := ipc.Response{OK: true}
	switch req.Cmd {
	case "start":
		resp.Snapshot = ctrl.Start()
	case "stop":
		resp.Snapshot = ctrl.Stop()
	case "enable":
		resp.Snapshot = ctrl.SetEnabled(true)
	case "disable":
		resp.Snapshot = ctrl.SetEnabled(false)
	case "toggle":
		resp.Snapshot = ctrl.Toggle()
	case "status":
		resp.Snapshot = ctrl.Status()
	case "quit":
		resp.Snapshot = ctrl.Status()
	default:
		resp.OK = false
		resp.Error = "unknown command"
	}
	_ = json.NewEncoder(conn).Encode(resp)
	if req.Cmd == "quit" && resp.OK {
		quit()
	}
}

func statusLabel(s controller.Snapshot) string {
	switch {
	case s.Owned:
		return "Playing hold music"
	case s.Working > 0 && !s.Enabled:
		return "Agent working (muted)"
	case s.Working > 0:
		return "Agent working"
	default:
		return "Agent: idle"
	}
}

func tooltip(s controller.Snapshot) string {
	if !s.Enabled {
		return "holdamp: off"
	}
	if s.Owned {
		return "holdamp: playing"
	}
	if s.Working > 0 {
		return "holdamp: waiting (other music)"
	}
	return "holdamp: on"
}
