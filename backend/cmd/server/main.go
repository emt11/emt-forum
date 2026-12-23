package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/emt11/emt-forum/backend/internal/app"
	"github.com/emt11/emt-forum/backend/internal/config"
	"github.com/emt11/emt-forum/backend/internal/db"
	"github.com/emt11/emt-forum/backend/internal/model"
	"go.uber.org/zap"
)

func run(log *zap.Logger) error {
	cfg, e := config.Load()
	if e != nil {
		return e
	}
	if len(os.Args) > 1 && os.Args[1] == "health" {
		addr := cfg.Addr
		if strings.HasPrefix(addr, ":") {
			addr = "127.0.0.1" + addr
		}
		client := http.Client{Timeout: 2500 * time.Millisecond}
		resp, err := client.Get("http://" + addr + "/api/health")
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return fmt.Errorf("health check failed: %d", resp.StatusCode)
		}
		return nil
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	database, e := db.Open(ctx, cfg.DatabaseURL, true)
	if e != nil {
		return e
	}
	if len(os.Args) > 1 {
		if len(os.Args) == 3 && os.Args[1] == "promote" {
			r := database.Model(&model.User{}).Where("username = ? AND role<>'demo'", strings.ToLower(os.Args[2])).Update("role", "admin")
			if r.Error != nil {
				return r.Error
			}
			if r.RowsAffected == 0 {
				return errors.New("no such registered member")
			}
			log.Info("administrator access granted")
			return nil
		}
		return errors.New("usage: server [promote username | health]")
	}
	forum, e := app.New(cfg, database, log)
	if e != nil {
		return e
	}
	defer forum.Close()
	if cfg.Seed {
		if e = forum.Seed(ctx); e != nil {
			return e
		}
	}
	srv := &http.Server{Addr: cfg.Addr, Handler: forum.Handler(), ReadHeaderTimeout: 6 * time.Second, ReadTimeout: 3 * time.Minute, WriteTimeout: 4 * time.Minute, IdleTimeout: 65 * time.Second}
	ch := make(chan error, 1)
	go func() { log.Info("EMT Forum API", zap.String("addr", cfg.Addr)); ch <- srv.ListenAndServe() }()
	select {
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	case err := <-ch:
		return err
	}
}
func main() {
	log, _ := zap.NewProduction()
	defer log.Sync()
	if e := run(log); e != nil {
		log.Fatal("server stopped", zap.Error(e))
	}
}
