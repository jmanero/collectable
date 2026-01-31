package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/jmanero/collectable/cmd/migrate"
	"github.com/jmanero/collectable/cmd/test"
	"github.com/jmanero/collectable/pkg/app"
	"github.com/jmanero/go-logging"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// CLI root
var CLI = cobra.Command{
	Use: "collectable",
}

// Global CLI flags
var (
	LogLevel = logging.NewLevel(zapcore.InfoLevel)
)

func init() {
	CLI.PersistentFlags().Var(LogLevel, "log-level", "Logging output level")
	CLI.PersistentFlags().StringVar(&app.Root, "root", app.Root, "Root path for database and asset storage")

	CLI.AddCommand(&migrate.CLI)
	CLI.AddCommand(&test.CLI)
	CLI.AddCommand(&Serve)
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, os.Kill)
	defer cancel()

	ctx = logging.New(ctx, zapcore.NewCore(
		zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()),
		zapcore.AddSync(CLI.OutOrStderr()),
		LogLevel,
	))

	err := CLI.ExecuteContext(ctx)
	if err != nil {
		panic(err)
	}
}

// Serve command
var Serve = cobra.Command{
	Use:  "serve",
	Args: cobra.NoArgs,
	RunE: serve,
}

func init() {
	Serve.PersistentFlags().StringVar(&app.Listen, "listen", app.Listen, "Listen address for HTTP service")
}

func serve(cmd *cobra.Command, _ []string) error {
	return app.Run(cmd.Context())
}
