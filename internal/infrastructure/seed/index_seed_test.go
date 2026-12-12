package seed

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestSeedIndicesSQLContainsCoreIndices(t *testing.T) {
	sqlData, err := os.ReadFile(filepath.Join("..", "..", "..", "data", "seed_indices.sql"))
	if err != nil {
		t.Fatalf("read seed_indices.sql: %v", err)
	}

	pattern := regexp.MustCompile(`(?m)^\('[^']+', '[^']+', '([^']+)', NULL, 'CN', 'index'`)
	matches := pattern.FindAllSubmatch(sqlData, -1)
	if len(matches) < 12 {
		t.Fatalf("index rows = %d, want at least 12", len(matches))
	}
	for _, expected := range []string{"上证指数", "深证成指", "创业板指", "沪深300", "中证500", "中证1000", "北证50"} {
		if !strings.Contains(string(sqlData), "'"+expected+"'") {
			t.Errorf("seed SQL is missing %s", expected)
		}
	}
}
