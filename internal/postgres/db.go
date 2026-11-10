package postgres

import (
	"context"
	"database/sql"
	"net"
	"net/url"
	"strconv"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/martin0b101/ilmarinen/config"
)

func NewDB(ctx context.Context, cfg config.DatabaseConfig) (*sql.DB, error) {
	db, err := sql.Open("pgx", buildDSN(cfg))
    if err != nil {
        return nil, err
    }

    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(5)
    db.SetConnMaxLifetime(5 * time.Minute)

    if err := db.PingContext(ctx); err != nil {
        db.Close()
        return nil, err
    }

    return db, nil
}

func buildDSN(cfg config.DatabaseConfig) string {
    u := &url.URL{
        Scheme: "postgres",
        User:   url.UserPassword(cfg.Username, cfg.Password),
        Host:   net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
        Path:   cfg.DatabaseName,
    }

    query := u.Query()
    query.Set("sslmode", "disable")
    u.RawQuery = query.Encode()

    return u.String()
}