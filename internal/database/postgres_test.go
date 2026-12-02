package database

import (
	"testing"

	"github.com/NoarMJ/inventory-api/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestBuildDSN_SpecialCharacters(t *testing.T) {
	// Fake test credentials containing characters that break a hand-built URL.
	cfg := config.Config{
		DBHost:     "localhost",
		DBPort:     5434,
		DBUser:     "test_user",
		DBPassword: "p@ss:w/rd?#%&x",
		DBName:     "test_db",
		DBSSLMode:  "disable",
	}

	// Parse the URL back with pgx itself: what pgx reads must match the input.
	parsed, err := pgxpool.ParseConfig(buildDSN(cfg))
	if err != nil {
		t.Fatalf("pgx could not parse DSN: %v", err)
	}

	conn := parsed.ConnConfig
	if conn.Password != cfg.DBPassword {
		t.Errorf("password = %q, want %q", conn.Password, cfg.DBPassword)
	}
	if conn.User != cfg.DBUser {
		t.Errorf("user = %q, want %q", conn.User, cfg.DBUser)
	}
	if conn.Host != cfg.DBHost {
		t.Errorf("host = %q, want %q", conn.Host, cfg.DBHost)
	}
	if conn.Port != uint16(cfg.DBPort) {
		t.Errorf("port = %d, want %d", conn.Port, cfg.DBPort)
	}
	if conn.Database != cfg.DBName {
		t.Errorf("database = %q, want %q", conn.Database, cfg.DBName)
	}
}
