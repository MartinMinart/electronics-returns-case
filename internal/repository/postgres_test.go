package repository

import (
	"os"
	"strings"
	"testing"
)

func TestParseDatabaseConfigAivenURI(t *testing.T) {
	config, err := parseDatabaseConfig("postgres://avnadmin:secret@pg-4e85720-iamartur1111-918d.a.aivencloud.com:23456/defaultdb?sslmode=require")
	if err != nil {
		t.Fatalf("parse Aiven URI: %v", err)
	}
	for _, want := range []string{
		"user='avnadmin'",
		"password='secret'",
		"host='pg-4e85720-iamartur1111-918d.a.aivencloud.com'",
		"port='23456'",
		"dbname='defaultdb'",
		"sslmode='require'",
		"connect_timeout=5",
	} {
		if !strings.Contains(config, want) {
			t.Fatalf("config %q does not contain %q", config, want)
		}
	}
}

func TestParseDatabaseConfigURIWithoutPort(t *testing.T) {
	config, err := parseDatabaseConfig("postgresql://avnadmin:pass@pg.example.com/assessment")
	if err != nil {
		t.Fatalf("parse URI without port: %v", err)
	}
	if !strings.Contains(config, "host='pg.example.com'") || !strings.Contains(config, "dbname='assessment'") {
		t.Fatalf("unexpected config: %q", config)
	}
	if !strings.Contains(config, "sslmode='require'") {
		t.Fatalf("sslmode should default to require: %q", config)
	}
	if strings.Contains(config, "port=") {
		t.Fatalf("port should stay unset for the lib/pq default 5432: %q", config)
	}
}

func TestParseDatabaseConfigLocalKeyValueDSN(t *testing.T) {
	dsn := "host=db port=5432 user=assessment password=assessment_local dbname=assessment sslmode=disable"
	config, err := parseDatabaseConfig(dsn)
	if err != nil {
		t.Fatalf("parse local DSN: %v", err)
	}
	if !strings.HasPrefix(config, dsn) || !strings.HasSuffix(config, "connect_timeout=5") {
		t.Fatalf("unexpected normalized DSN: %q", config)
	}
}

func TestParseDatabaseConfigRejectsInvalidDSN(t *testing.T) {
	cases := []string{
		"",
		"   ",
		"assessment:local@tcp(db:" + "3306)/assessment",
		"mysql" + "://assessment:local@db:" + "3306/assessment",
		"http://user:pass@host:5432/assessment",
		"postgres://host:5432/assessment",
		"postgres://user:pass@host:5432",
		"host=db port",
		"host='db",
		"port=5432 user=assessment",
	}
	for _, dsn := range cases {
		if config, err := parseDatabaseConfig(dsn); err == nil {
			t.Fatalf("expected error for %q, got %q", dsn, config)
		}
	}
}

func TestRepositoryQueriesUsePostgresSyntax(t *testing.T) {
	source, err := os.ReadFile("postgres.go")
	if err != nil {
		t.Fatalf("read postgres.go: %v", err)
	}
	text := string(source)
	for _, banned := range []string{"go-sql-driver" + "/mysql", "mysql", "DATE_" + "FORMAT", "IF" + "NULL", "AUTO_" + "INCREMENT", "?"} {
		if strings.Contains(text, banned) {
			t.Fatalf("postgres.go contains %q", banned)
		}
	}
	for _, want := range []string{"$1", "TO_CHAR(", "sql.Open(\"postgres\"", "\"github.com/lib/pq\""} {
		if !strings.Contains(text, want) {
			t.Fatalf("postgres.go does not contain %q", want)
		}
	}
}
