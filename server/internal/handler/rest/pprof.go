package rest

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/dqso/mincer/server/internal/log"
)

type PprofServer struct {
	logger log.Logger
	config configPprof
	server *http.Server
}

type configPprof interface {
	PprofAddress() string
}

func NewPprofServer(logger log.Logger, config configPprof, handler http.Handler) *PprofServer {
	s := &PprofServer{
		logger: logger.With(log.Module("pprof_server")),
		config: config,
		server: &http.Server{
			Addr:    config.PprofAddress(),
			Handler: handler,
		},
	}
	return s
}

func (s PprofServer) Start(ctx context.Context) error {
	chErr := make(chan error)
	go func() {
		defer close(chErr)
		if err := s.server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			s.logger.Error("listen and serve error", log.Err(err))
			chErr <- err
		}
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-chErr:
		return err
	case <-time.After(time.Millisecond * 100):
		return nil
	}
}

func (s PprofServer) Close(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
