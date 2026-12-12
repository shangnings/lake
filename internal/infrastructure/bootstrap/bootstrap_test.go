package bootstrap

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrationManifestIsComplete(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	versions := make(map[string]struct{}, len(migrationFiles))

	for _, migration := range migrationFiles {
		if migration.Version == "" || migration.Name == "" || migration.Path == "" {
			t.Fatalf("invalid migration entry: %+v", migration)
		}
		if _, exists := versions[migration.Version]; exists {
			t.Fatalf("duplicate migration version: %s", migration.Version)
		}
		versions[migration.Version] = struct{}{}

		data, err := os.ReadFile(filepath.Join(root, migration.Path))
		if err != nil {
			t.Fatalf("read migration %s: %v", migration.Version, err)
		}
		if len(data) == 0 {
			t.Fatalf("migration %s is empty", migration.Version)
		}
		if got := checksumSQL(data); len(got) != 64 {
			t.Fatalf("migration %s checksum length = %d", migration.Version, len(got))
		}
	}
}

func TestChecksumSQLIsStable(t *testing.T) {
	data := []byte("SELECT 1;")
	first := checksumSQL(data)
	second := checksumSQL(data)
	if first != second {
		t.Fatalf("checksum is not stable: %s != %s", first, second)
	}
	if first == checksumSQL([]byte("SELECT 2;")) {
		t.Fatal("different SQL produced the same checksum")
	}
}
