// Command selfcontrold is the root daemon (launched by systemd). Needs root:
// CAP_NET_ADMIN for nftables, CAP_LINUX_IMMUTABLE for chattr.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/u85858558/selfcontrol/internal/blocker"
	"github.com/u85858558/selfcontrol/internal/daemon"
	"github.com/u85858558/selfcontrol/internal/session"
)

func main() {
	if os.Geteuid() != 0 {
		log.Fatal("selfcontrold must run as root")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	store := session.NewStore(session.StatePath)
	b := &blocker.Multi{Backends: []blocker.Blocker{
		blocker.NewHosts(),
		blocker.NewNFTables(),
	}}

	d := daemon.New(store, b)

	// Restore before starting the server, or an incoming command could clobber it.
	if err := d.Restore(ctx); err != nil {
		log.Fatalf("restore state: %v", err)
	}

	srv := daemon.NewServer(d, "")

	go func() {
		if err := srv.Listen(ctx); err != nil {
			log.Printf("socket server stopped: %v", err)
		}
	}()

	log.Println("selfcontrold started")
	if err := d.Run(ctx); err != nil {
		log.Fatalf("daemon exited with error: %v", err)
	}
	log.Println("selfcontrold stopped")
}
