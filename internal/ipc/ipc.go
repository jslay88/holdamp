package ipc

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"holdamp/internal/controller"
	"holdamp/internal/paths"
)

type Request struct {
	Cmd string `json:"cmd"`
}

type Response struct {
	controller.Snapshot
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

func Dial(timeout time.Duration) (net.Conn, error) {
	return net.DialTimeout("unix", paths.Socket(), timeout)
}

func Call(cmd string) (Response, error) {
	conn, err := Dial(2 * time.Second)
	if err != nil {
		return Response{}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))

	if err := json.NewEncoder(conn).Encode(Request{Cmd: cmd}); err != nil {
		return Response{}, err
	}
	var resp Response
	if err := json.NewDecoder(conn).Decode(&resp); err != nil {
		return Response{}, err
	}
	if !resp.OK {
		if resp.Error == "" {
			resp.Error = "request failed"
		}
		return resp, fmt.Errorf("%s", resp.Error)
	}
	return resp, nil
}

func Alive() bool {
	conn, err := Dial(200 * time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func Listen() (net.Listener, error) {
	sock := paths.Socket()
	if err := os.MkdirAll(filepath.Dir(sock), 0o700); err != nil {
		return nil, err
	}
	if Alive() {
		return nil, fmt.Errorf("holdamp is already running")
	}
	_ = os.Remove(sock)
	ln, err := net.Listen("unix", sock)
	if err != nil {
		return nil, err
	}
	_ = os.Chmod(sock, 0o600)
	return ln, nil
}
