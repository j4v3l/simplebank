package webapp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAssistantCalculatesComparison(t *testing.T) {
	totals := categoryTotals{income: 702000, expense: 505660, previous: 442285, previousIncome: 620000, currentCount: 9, previousCount: 7}
	change := categoryTotals{category: "Travel", expense: 57650, previous: 29750}
	biggest := categoryTotals{category: "Housing", largest: 179000}
	result := formatFacts("USD", time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC), 2067000, totals, change, biggest)
	for _, part := range []string{"20670.00", "net 1963.40", "up 633.75", "net 1777.15", "297.50 to 576.50", "1790.00"} {
		require.Contains(t, result, part)
	}
	totals.previousCount = 0
	limited := formatFacts("USD", time.Now(), 0, totals, change, biggest)
	require.Contains(t, limited, "Too little activity")
	require.NotContains(t, limited, "up 633.75")
}

func TestAssistantLocalOnly(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	t.Setenv("OLLAMA_URL", "https://example.test")
	a := newAssistant(ctx)
	require.Empty(t, a.base)
	require.Error(t, a.call(ctx, "chat", nil, nil))
	var hits int
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.URL.Path == "/api/show" {
			_ = json.NewEncoder(w).Encode(map[string]string{"model": "local"})
			return
		}
		http.Error(w, "unexpected call", 400)
	}))
	a.base = mock.URL
	a.prepare(ctx)
	mock.Close()
	require.Equal(t, 1, hits)
}
