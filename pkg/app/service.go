package app

import (
	"context"
	"errors"
	"net"
	"net/http"

	"github.com/jmanero/go-logging"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

var Router = http.NewServeMux()

func Run(ctx context.Context) error {
	ctx, logger := logging.Named(ctx, "service")
	server := http.Server{
		Handler:           Router,
		ReadTimeout:       ReadTimeout,
		ReadHeaderTimeout: ReadHeaderTimeout,
		WriteTimeout:      WriteTimeout,
		IdleTimeout:       IdleTimeout,
		MaxHeaderBytes:    MaxHeaderBytes,
		ErrorLog:          zap.NewStdLog(logger.Named("http")),
	}

	listener, err := net.Listen("tcp", Listen)
	if err != nil {
		return err
	}

	var group errgroup.Group
	group.Go(func() error {
		err := server.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return err
	})

	group.Go(func() error {
		<-ctx.Done()
		return server.Shutdown(context.Background())
	})

	logger.Info("Serving HTTP", zap.String("listen", Listen))
	return group.Wait()
}
