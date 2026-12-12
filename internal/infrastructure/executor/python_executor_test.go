package executor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shangnings/lake/internal/domain/entity"
)

func TestPythonScriptExecutorCallsChanService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/api/screening/tasks/42/run" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","task_id":42,"result_count":7}`))
	}))
	defer server.Close()

	t.Setenv("LAKE_CHAN_SERVICE_URL", server.URL)
	executor := NewPythonScriptExecutor(nil)
	result := executor.Execute(context.Background(), &entity.Task{ID: 42})

	if result.Status != "success" {
		t.Fatalf("status = %s, error = %s", result.Status, result.ErrorMessage)
	}
	if result.ResultCount != 7 {
		t.Fatalf("result count = %d, want 7", result.ResultCount)
	}
}

func TestPythonScriptExecutorReportsChanServiceFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"detail":"screening failed"}`, http.StatusInternalServerError)
	}))
	defer server.Close()

	t.Setenv("LAKE_CHAN_SERVICE_URL", server.URL)
	executor := NewPythonScriptExecutor(nil)
	result := executor.Execute(context.Background(), &entity.Task{ID: 9})

	if result.Status != "failed" {
		t.Fatalf("status = %s, want failed", result.Status)
	}
}
