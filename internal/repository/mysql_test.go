package repository

import "testing"

func TestParseDatabaseConfigAivenURI(t *testing.T) {
	config, err := parseDatabaseConfig("mysql://avnadmin:secret@mysql.example.com:12345/defaultdb?ssl-mode=REQUIRED")
	if err != nil {
		t.Fatalf("parse Aiven URI: %v", err)
	}
	if config.User != "avnadmin" || config.Passwd != "secret" {
		t.Fatalf("unexpected credentials: %s", config.User)
	}
	if config.Addr != "mysql.example.com:12345" || config.DBName != "defaultdb" {
		t.Fatalf("unexpected address/database: %s/%s", config.Addr, config.DBName)
	}
	if config.TLSConfig != "skip-verify" {
		t.Fatalf("TLS config: got %q, want skip-verify", config.TLSConfig)
	}
}

func TestParseDatabaseConfigLocalDSN(t *testing.T) {
	config, err := parseDatabaseConfig("assessment:local@tcp(db:3306)/assessment")
	if err != nil {
		t.Fatalf("parse local DSN: %v", err)
	}
	if config.User != "assessment" || config.Addr != "db:3306" || config.DBName != "assessment" {
		t.Fatalf("unexpected local config: %+v", config)
	}
}
