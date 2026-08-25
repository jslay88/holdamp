package main

import (
	"fmt"
	"io"
	"os"

	"holdamp/internal/daemon"
	"holdamp/internal/ipc"
)

func main() {
	cmd := "daemon"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}

	switch cmd {
	case "daemon", "serve":
		if err := daemon.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "holdamp: %v\n", err)
			os.Exit(1)
		}
	case "start", "stop", "enable", "disable", "toggle", "status", "quit":
		drainHookInput()
		if err := runClient(cmd); err != nil {
			if cmd == "start" || cmd == "stop" {
				os.Exit(0)
			}
			fmt.Fprintf(os.Stderr, "holdamp: %v\n", err)
			os.Exit(1)
		}
	case "-h", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "holdamp: unknown command %q\n", cmd)
		fmt.Print(usage)
		os.Exit(2)
	}
}

func runClient(cmd string) error {
	resp, err := ipc.Call(cmd)
	if err != nil {
		if cmd == "start" || cmd == "stop" {
			return nil
		}
		return err
	}
	switch cmd {
	case "status", "enable", "disable", "toggle":
		fmt.Println(formatStatus(resp))
	}
	return nil
}

func formatStatus(resp ipc.Response) string {
	enabled := "off"
	if resp.Enabled {
		enabled = "on"
	}
	return fmt.Sprintf("enabled=%s working=%d owned=%t playing=%t", enabled, resp.Working, resp.Owned, resp.Playing)
}

func drainHookInput() {
	info, err := os.Stdin.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice != 0 {
		return
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(os.Stdin, 1<<20))
}

const usage = `holdamp — waiting music for Cursor agent sessions

usage:
  holdamp            start the tray daemon
  holdamp start      agent started (Cursor hook)
  holdamp stop       agent finished (Cursor hook)
  holdamp enable     allow waiting music
  holdamp disable    mute waiting music
  holdamp toggle
  holdamp status
  holdamp quit
`
