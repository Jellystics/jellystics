package config_test

import (
	"testing"

	"github.com/Jellystics/Jellystics/internal/config"
	"github.com/jackc/pgx/v5"
)

// Whatever the password holds, the driver must read it back unchanged and the
// other settings must stay in place.
func TestLoad_DSNKeepsSpecialCharacters(t *testing.T) {
	for _, pass := range []string{"", "plain", "with space", "x sslmode=require", "quo'te", `back\slash`, `'\ '`, "p@ss#w%rd", "a\tb"} {
		clearEnv(t)
		t.Setenv("JWT_SECRET", "s")
		t.Setenv("POSTGRES_PASSWORD", pass)
		t.Setenv("PGPASSWORD", "")
		t.Setenv("PGPASSFILE", "/dev/null")
		cfg, err := config.Load()
		if err != nil {
			t.Fatal(err)
		}
		got, err := pgx.ParseConfig(cfg.DBUrl)
		if err != nil {
			t.Errorf("password %q: unparsable DSN: %v", pass, err)
			continue
		}
		if got.Password != pass || got.Database != "jellystics" || got.Host != "localhost" || got.TLSConfig != nil {
			t.Errorf("password %q: driver reads password %q database %q host %q", pass, got.Password, got.Database, got.Host)
		}
	}
}
