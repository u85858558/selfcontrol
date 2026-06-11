package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"os"
	"time"

	"github.com/u85858558/selfcontrol/internal/ipc"
	"github.com/u85858558/selfcontrol/internal/session"
)

const requestTimeout = 30 * time.Second

type Server struct {
	d    *Daemon
	path string
}

func NewServer(d *Daemon, path string) *Server {
	if path == "" {
		path = ipc.SocketPath
	}
	return &Server{d: d, path: path}
}

// Listen opens the socket (0666 so the unprivileged TUI can connect; safe because
// the dangerous command, Stop, is guarded by the daemon, not the permissions).
func (s *Server) Listen(ctx context.Context) error {
	if err := os.Remove(s.path); err != nil && !os.IsNotExist(err) {
		return err
	}

	lc := net.ListenConfig{}
	ln, err := lc.Listen(ctx, "unix", s.path)
	if err != nil {
		return err
	}
	defer ln.Close()

	if err := os.Chmod(s.path, 0o666); err != nil {
		return err
	}

	go func() {
		<-ctx.Done()
		ln.Close()
	}()

	log.Printf("socket server listening on %s", s.path)
	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			log.Printf("accept: %v", err)
			continue
		}
		go s.handle(ctx, conn)
	}
}

func (s *Server) handle(ctx context.Context, conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(requestTimeout))

	var req ipc.Request
	if err := json.NewDecoder(conn).Decode(&req); err != nil {
		writeResponse(conn, ipc.Response{OK: false, Error: "invalid request: " + err.Error()})
		return
	}

	reqCtx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	st, err := s.dispatch(reqCtx, req)
	resp := ipc.Response{OK: err == nil, State: st}
	if err != nil {
		resp.Error = err.Error()
	}
	// The command already executed; if the write fails the session still started.
	// Truth lives on the daemon — the client should re-read status on error.
	writeResponse(conn, resp)
}

func (s *Server) dispatch(ctx context.Context, req ipc.Request) (*session.State, error) {
	switch req.Command {
	case ipc.CmdStatus:
		return s.d.Status(), nil
	case ipc.CmdStart:
		return s.d.Start(ctx, req.Duration, req.Domains)
	case ipc.CmdStop:
		return s.d.Stop(ctx)
	case ipc.CmdExtend:
		return s.d.Extend(ctx, req.Duration)
	default:
		return nil, errors.New("unknown command: " + string(req.Command))
	}
}

func writeResponse(conn net.Conn, resp ipc.Response) {
	if err := json.NewEncoder(conn).Encode(resp); err != nil {
		log.Printf("respond to client: %v", err)
	}
}
