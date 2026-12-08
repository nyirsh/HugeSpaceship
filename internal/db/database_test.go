package db

import (
	"testing"

	"github.com/HugeSpaceship/HugeSpaceship/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestGetDSN(t *testing.T) {
	cfg := &config.Config{}
	cfg.Database.Username = "hs user"
	cfg.Database.Password = "p@ss:w/rd?#%"
	cfg.Database.Host = "db.example.com"
	cfg.Database.Port = 5433
	cfg.Database.Database = "huge spaceship"
	cfg.Database.ApplicationName = "HugeSpaceship Prod & Co"

	parsed, err := pgxpool.ParseConfig(GetDSN(cfg))
	if err != nil {
		t.Fatal(err)
	}
	c := parsed.ConnConfig
	if c.User != "hs user" || c.Password != "p@ss:w/rd?#%" || c.Host != "db.example.com" || c.Port != 5433 ||
		c.Database != "huge spaceship" || c.RuntimeParams["application_name"] != "HugeSpaceship Prod & Co" {
		t.Errorf("got user %q password %q host %q port %d database %q application_name %q",
			c.User, c.Password, c.Host, c.Port, c.Database, c.RuntimeParams["application_name"])
	}

	cfg.Database.Host = "::1"
	if parsed, err := pgxpool.ParseConfig(GetDSN(cfg)); err != nil || parsed.ConnConfig.Host != "::1" {
		t.Errorf("IPv6 host: %v", err)
	}
}
