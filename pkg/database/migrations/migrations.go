package migrations

import (
	"context"
	"errors"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	// Register cockroachdb database driver
	_ "github.com/golang-migrate/migrate/v4/database/cockroachdb"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/jmanero/collectable/assets"
	"github.com/jmanero/collectable/pkg/database"
	"github.com/jmanero/go-logging"
)

// New creates a new migrator for an sqlite3 sql.DB instance
func New() (*migrate.Migrate, error) {
	dsn := database.DSN
	dsn.Scheme = "cockroachdb"

	source, err := iofs.New(assets.Embedded, "migrations/postgres")
	if err != nil {
		return nil, err
	}

	return migrate.NewWithSourceInstance("iofs", source, dsn.String())
}

// To migrates an sqlite3 sql.DB instance to a specified schema version
func To(ctx context.Context, version uint, force bool) error {
	_, logger := logging.Named(ctx, "migrate", zap.Uint("to", version))

	migrator, err := New()
	if err != nil {
		return err
	}

	migrator.Log = NewLogger(logger, zapcore.InfoLevel)
	if force {
		err = migrator.Force(int(version))
	} else {
		err = migrator.Migrate(version)
	}

	if errors.Is(err, migrate.ErrNoChange) {
		logger.Info("Database is up to date")
		return nil
	}

	return err
}

// Up migrates an sqlite3 sql.DB instance a newer embedded schema version
func Up(ctx context.Context) error {
	_, logger := logging.Named(ctx, "migrate", zap.String("target", "up"))

	migrator, err := New()
	if err != nil {
		return err
	}

	migrator.Log = NewLogger(logger, zapcore.InfoLevel)
	err = migrator.Up()

	if errors.Is(err, migrate.ErrNoChange) {
		logger.Info("Database is up to date")
		return nil
	}

	return err
}

func Down(ctx context.Context) error {
	_, logger := logging.Named(ctx, "migrate", zap.String("target", "down"))

	migrator, err := New()
	if err != nil {
		return err
	}

	migrator.Log = NewLogger(logger, zapcore.InfoLevel)
	err = migrator.Down()

	if errors.Is(err, migrate.ErrNoChange) {
		logger.Info("Database is up to date")
		return nil
	}

	return err
}

func Drop(ctx context.Context) error {
	_, logger := logging.Named(ctx, "migrate", zap.String("target", "down"))

	migrator, err := New()
	if err != nil {
		return err
	}

	migrator.Log = NewLogger(logger, zapcore.InfoLevel)
	err = migrator.Drop()

	if errors.Is(err, migrate.ErrNoChange) {
		logger.Info("Database is up to date")
		return nil
	}

	return err
}
