package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/zxh326/kite/pkg/common"
	"github.com/zxh326/kite/pkg/handlers/resources"
)

func TestNormalizeSearchLimit(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  int
	}{
		{name: "valid lower bound", input: 1, want: 1},
		{name: "valid upper bound", input: 100, want: 100},
		{name: "zero defaults", input: 0, want: defaultSearchLimit},
		{name: "negative defaults", input: -1, want: defaultSearchLimit},
		{name: "too large defaults", input: 101, want: defaultSearchLimit},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeSearchLimit(tt.input)
			if got != tt.want {
				t.Fatalf("normalizeSearchLimit(%d) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestSortResults(t *testing.T) {
	results := []common.SearchResult{
		{Name: "pod-1", ResourceType: "pods"},
		{Name: "target", ResourceType: "namespaces"},
		{Name: "target", ResourceType: "deployments"},
		{Name: "target-x", ResourceType: "services"},
	}

	sortResults(results, "target")

	if results[0].Name != "target" || results[0].ResourceType != "deployments" {
		t.Fatalf("first result mismatch: got %s/%s", results[0].Name, results[0].ResourceType)
	}
	if results[1].Name != "target" || results[1].ResourceType != "namespaces" {
		t.Fatalf("second result mismatch: got %s/%s", results[1].Name, results[1].ResourceType)
	}
}

func TestGlobalSearchNegativeLimitDoesNotPanic(t *testing.T) {
	oldSearchFuncs := resources.SearchFuncs
	resources.SearchFuncs = map[string]func(*gin.Context, string, int64) ([]common.SearchResult, error){}
	t.Cleanup(func() {
		resources.SearchFuncs = oldSearchFuncs
	})

	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/search?q=po&limit=-1", nil)

	handler := NewSearchHandler()

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("GlobalSearch panicked with negative limit: %v", r)
		}
	}()

	handler.GlobalSearch(ctx)

	if rec.Code != http.StatusOK {
		t.Fatalf("unexpected status code: got %d, want %d", rec.Code, http.StatusOK)
	}
}
