package strategy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultFormula(t *testing.T) {
	codes := []string{
		"momentum",
		"breakout",
		"reversal",
		"shadow_line",
		"golden_needle",
		"macd_divergence",
		"simple_volume_spike",
	}

	for _, code := range codes {
		formula := DefaultFormula(code)
		if strings.TrimSpace(formula) == "" {
			t.Errorf("DefaultFormula(%q) is empty", code)
		}
		if !strings.Contains(formula, "XG:") {
			t.Errorf("DefaultFormula(%q) does not contain an XG condition", code)
		}
	}
	if got := DefaultFormula("unknown"); got != "" {
		t.Errorf("DefaultFormula(unknown) = %q, want empty", got)
	}
}

func TestDefaultFormulasMatchInitSQL(t *testing.T) {
	sqlData, err := os.ReadFile(filepath.Join("..", "..", "..", "scripts", "init_db.sql"))
	if err != nil {
		t.Fatalf("read init_db.sql: %v", err)
	}

	codes := []string{
		"momentum",
		"breakout",
		"reversal",
		"shadow_line",
		"golden_needle",
		"macd_divergence",
		"simple_volume_spike",
	}
	for _, code := range codes {
		formula := DefaultFormula(code)
		if !strings.Contains(string(sqlData), formula) {
			t.Errorf("init_db.sql does not match DefaultFormula(%q)", code)
		}
	}
}
