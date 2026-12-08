package db

import (
	"context"
	"errors"
	"github.com/HugeSpaceship/HugeSpaceship/internal/config"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	pgxUUID "github.com/vgarvardt/pgx-google-uuid/v5"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
)

var poolConnType = reflect.TypeFor[*pgxpool.Conn]()
var noConnectionError = errors.New("no connection")

const ConnCtxKey = "db_conn"

func GetConnection(ctx context.Context) (*pgxpool.Conn, error) {
	conn := ctx.Value(ConnCtxKey)

	if conn == nil {
		return nil, noConnectionError
	}

	connType := reflect.TypeOf(conn)

	if !connType.ConvertibleTo(poolConnType) {
		return nil, noConnectionError
	}

	return conn.(*pgxpool.Conn), nil
}

func GetRequestConnection(r *http.Request) (*pgxpool.Conn, error) {
	return GetConnection(r.Context())
}

// GetDSN builds the database URL from the config, escaping each part so that any character, like
// an @ in the password or a space in the application name, is allowed
func GetDSN(cfg *config.Config) string {
	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.Database.Username, cfg.Database.Password),
		Host:     net.JoinHostPort(cfg.Database.Host, strconv.Itoa(int(cfg.Database.Port))),
		Path:     "/" + cfg.Database.Database,
		RawQuery: url.Values{"application_name": {cfg.Database.ApplicationName}}.Encode(),
	}
	return dsn.String()
}

// Open initializes a connection to the database based on the fields in cfg.
func Open(cfg *config.Config) *pgxpool.Pool {

	dbDSN := GetDSN(cfg)

	dbCfg, err := pgxpool.ParseConfig(dbDSN) // We don't need to use the field parser because we already have all the fields
	if err != nil {
		slog.Error("Failed to parse database config, please check the server configuration", "error", err)
		panic(err)
	}

	dbCfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		pgxUUID.Register(conn.TypeMap()) // Allows us to use UUIDs in SQL
		return nil
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), dbCfg)
	if err != nil {
		panic(err.Error())
	}
	return pool
}
