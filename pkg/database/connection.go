package database

import (
	"context"
	"net/url"
	"os"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jmanero/collectable/pkg/util"
)

var (
	conn *pgx.Conn
	err  error
	once sync.Once
)

var DSN = url.URL{
	Scheme: "postgres",
	User: url.UserPassword(
		util.Options(os.Getenv("COLLECTABLE_DB_USER"), "application"),
		util.Options(os.Getenv("COLLECTABLE_DB_PASS")),
	),
	Host:     util.Options(os.Getenv("COLLECTABLE_DB_HOST")),
	Path:     util.Options(os.Getenv("COLLECTABLE_DB_DATABASE"), "collectable"),
	RawQuery: "sslmode=verify-full",
}

func Open(ctx context.Context) (*pgx.Conn, error) {
	once.Do(func() { conn, err = pgx.Connect(ctx, DSN.String()) })
	return conn, err
}

func Begin(ctx context.Context, opts pgx.TxOptions) (pgx.Tx, error) {
	return conn.BeginTx(ctx, opts)
}
