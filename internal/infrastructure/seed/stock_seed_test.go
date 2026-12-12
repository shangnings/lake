package seed

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestSeedStocksSQLContainsNamedAStockDirectory(t *testing.T) {
	sqlData, err := os.ReadFile(filepath.Join("..", "..", "..", "data", "seed_stocks.sql"))
	if err != nil {
		t.Fatalf("read seed_stocks.sql: %v", err)
	}
	if !strings.Contains(string(sqlData), "ON DUPLICATE KEY UPDATE") {
		t.Fatal("seed_stocks.sql must support backfilling existing stock rows")
	}

	rowPattern := regexp.MustCompile(`(?m)^\('([0-9]{6})', '([0-9]{6}\.(?:SH|SZ|BJ))', '([^']+)', NULL, 'CN', 'stock', (?:NULL|'[0-9]{4}-[0-9]{2}-[0-9]{2}'), 'active', '(SH|SZ|BJ)'`)
	matches := rowPattern.FindAllSubmatch(sqlData, -1)
	if len(matches) < 5000 {
		t.Fatalf("named stock rows = %d, want at least 5000", len(matches))
	}

	seen := make(map[string]struct{}, len(matches))
	for _, match := range matches {
		code := string(match[1])
		name := string(match[3])
		if code == "" || name == "" {
			t.Fatalf("invalid stock row: code=%q name=%q", code, name)
		}
		if _, exists := seen[code]; exists {
			t.Fatalf("duplicate stock code in seed SQL: %s", code)
		}
		seen[code] = struct{}{}
	}
}
