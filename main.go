package main

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/auth"
	"github.com/11DingKing/apprenticeship-quality-go/config"
	"github.com/11DingKing/apprenticeship-quality-go/httpapi"
	"github.com/11DingKing/apprenticeship-quality-go/repository"
	"github.com/11DingKing/apprenticeship-quality-go/service"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"github.com/11DingKing/apprenticeship-quality-go/worker"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	db, e := storage.Open(ctx, cfg.DBPath)
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		log.Fatal(e)
	}
	users := repository.Users{DB: db.SQL}
	sessions := repository.Sessions{DB: db.SQL}
	positions := repository.Positions{DB: db.SQL}
	placements := repository.Placements{DB: db.SQL}
	audit := repository.Audit{DB: db.SQL}
	jobs := repository.Jobs{DB: db.SQL}
	as := auth.Service{Users: users, Sessions: sessions, TTL: 24 * time.Hour}
	ps := service.PlacementService{DB: db.SQL, Positions: positions, Placements: placements, Audit: audit}
	es := service.EvidenceService{Evidence: repository.Evidence{DB: db.SQL}, Placements: placements, Jobs: jobs}
	ss := service.SafetyService{DB: db.SQL}
	srv := &http.Server{Addr: cfg.Addr, Handler: (httpapi.Server{Auth: as, Placements: ps, Evidence: es, Safety: ss, Audits: audit, DB: db.SQL}).Handler()}
	w := &worker.Worker{Jobs: jobs, Stop: make(chan struct{})}
	go w.Run(ctx)
	go func() {
		<-ctx.Done()
		shut, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		_ = srv.Shutdown(shut)
	}()
	log.Printf("listening on %s", cfg.Addr)
	if e := srv.ListenAndServe(); e != nil && e != http.ErrServerClosed {
		log.Fatal(e)
	}
}
