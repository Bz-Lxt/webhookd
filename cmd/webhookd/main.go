package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Bz-Lxt/webhookd/config"
	"github.com/Bz-Lxt/webhookd/engine"
	"github.com/Bz-Lxt/webhookd/httpapi"
)

func main() {
	var (
		dir  = flag.String("data", "data", "data directory for hook.sqlite and journal.wal")
		addr = flag.String("addr", ":8080", "HTTP listen address")
	)
	flag.Parse()
	cfg, err := config.Normalize(config.FromEnv(config.Config{Dir: *dir, Addr: *addr}))
	if err != nil {
		log.Fatal(err)
	}
	r, err := engine.Open(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer r.Close()
	srv := httpapi.New(r, cfg.Addr)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()
	log.Printf("webhookd listen %s data=%s", cfg.Addr, cfg.Dir)
	if err := srv.ListenAndServe(); err != nil {
		log.Print(err)
	}
}
