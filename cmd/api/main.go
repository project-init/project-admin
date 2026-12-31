package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	gcfg "github.com/project-init/gommon/pkg/cfg"
	"github.com/project-init/gommon/pkg/sre/log"
	"github.com/project-init/project-admin/internal/api"
	"github.com/project-init/project-admin/internal/config"
	"github.com/project-init/project-admin/internal/dep"
)

func main() {
	cfg := config.GetConfig()
	log.Set(&cfg.LoggingConfig)
	log.Get().Info("starting server", "app", config.AppName, "cfg", gcfg.MapAndRedact(cfg))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	deps, err := dep.New(ctx)
	if err != nil {
		log.Get().Error(err.Error())
		return
	}

	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	// SSR is served without TLS here; the edge proxy can terminate TLS.
	protocols.SetUnencryptedHTTP2(true)

	server := http.Server{
		Addr:      ":9001",
		Handler:   api.NewRouter(deps),
		Protocols: protocols,
	}

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if err != nil && err != http.ErrServerClosed {
			log.Get().Error(err.Error())
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Get().Error(err.Error())
		}
	}
}
