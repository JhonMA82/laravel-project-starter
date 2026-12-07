package services

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5"
)

// Probe validates the exact connection LPS will hand to the application:
// TCP, authentication and a minimal query. It distinguishes an unreachable
// server from one that rejects the credentials so Auto only provisions a
// container when nobody is listening.
func Probe(ctx context.Context, database, dsn string) error {
	parsed, err := parseDSN(dsn, database)
	if err != nil {
		return err
	}
	address := databaseAddress(parsed, database)
	connection, err := net.DialTimeout("tcp", address, 3*time.Second)
	if err != nil {
		return &UnreachableError{Address: address, Err: err}
	}
	_ = connection.Close()
	probeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	switch database {
	case "postgres":
		return probePostgres(probeCtx, dsn)
	case "mysql":
		return probeMySQL(probeCtx, parsed)
	}
	return fmt.Errorf("unsupported database %q", database)
}

func probePostgres(ctx context.Context, dsn string) error {
	connection, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return fmt.Errorf("the PostgreSQL server is reachable but the connection failed: %w", err)
	}
	defer connection.Close(ctx)
	var one int
	if err := connection.QueryRow(ctx, "select 1").Scan(&one); err != nil {
		return fmt.Errorf("the PostgreSQL server is reachable but rejected a query: %w", err)
	}
	return nil
}

func probeMySQL(ctx context.Context, parsed *url.URL) error {
	config := mysql.NewConfig()
	config.User = ""
	config.Net = "tcp"
	config.Addr = databaseAddress(parsed, "mysql")
	config.DBName = strings.TrimPrefix(parsed.Path, "/")
	config.Timeout = 5 * time.Second
	config.ReadTimeout = 10 * time.Second
	if parsed.User != nil {
		config.User = parsed.User.Username()
		if password, ok := parsed.User.Password(); ok {
			config.Passwd = password
		}
	}
	config.Params = map[string]string{}
	for key, values := range parsed.Query() {
		if len(values) > 0 {
			config.Params[key] = values[0]
		}
	}
	connection, err := sql.Open("mysql", config.FormatDSN())
	if err != nil {
		return err
	}
	defer connection.Close()
	if err := connection.PingContext(ctx); err != nil {
		return fmt.Errorf("the MySQL server is reachable but the connection failed: %w", err)
	}
	return nil
}
