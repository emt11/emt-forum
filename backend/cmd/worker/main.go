package main

import (
	"context"
	"github.com/emt11/emt-forum/backend/internal/config"
	"github.com/emt11/emt-forum/backend/internal/db"
	"github.com/emt11/emt-forum/backend/internal/storage"
	"github.com/emt11/emt-forum/backend/internal/task"
	"github.com/hibiken/asynq"
	"log"
)

func main() {
	cfg, e := config.Load()
	if e != nil {
		log.Fatal(e)
	}
	database, e := db.Open(context.Background(), cfg.DatabaseURL, false)
	if e != nil {
		log.Fatal(e)
	}
	files, e := storage.New(cfg)
	if e != nil {
		log.Fatal(e)
	}
	server := asynq.NewServer(task.Connection(cfg), asynq.Config{Concurrency: 2})
	mux := asynq.NewServeMux()
	mux.Handle(task.Kind, task.Processor{DB: database, Files: files})
	if e = server.Run(mux); e != nil {
		log.Fatal(e)
	}
}
