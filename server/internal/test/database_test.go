package test

import (
	"testing"
	"time"

	"github.com/NoarMJ/inventory-api/internal/config"
	"github.com/NoarMJ/inventory-api/internal/database"
)

func TestNewPoolConfig_SpecialCharacters(t *testing.T) {
	// Fake test credentials containing characters that break a hand-built URL.
	cfg := config.Config{
		DBHost:     "localhost",
		DBPort:     5434,
		DBUser:     "test_user",
		DBPassword: "p@ss:w/rd?#%&x",
		DBName:     "test_db",
		DBSSLMode:  "disable",
	}

	// NewPoolConfig parses the connection URL with pgx without connecting,
	// so we can check exactly what pgx understood.
	poolConfig, err := database.NewPoolConfig(cfg)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	conn := poolConfig.ConnConfig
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

func TestNewPoolConfig_PoolSettings(t *testing.T) {
	cfg := config.Config{
		DBHost: "localhost", DBPort: 5432, DBUser: "u", DBPassword: "p", DBName: "db", DBSSLMode: "disable",
	}

	poolConfig, err := database.NewPoolConfig(cfg)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if poolConfig.MaxConns != 10 || poolConfig.MinConns != 2 || poolConfig.MaxConnLifetime != time.Hour {
		t.Errorf("unexpected pool settings: max=%d min=%d lifetime=%s",
			poolConfig.MaxConns, poolConfig.MinConns, poolConfig.MaxConnLifetime)
	}
}
