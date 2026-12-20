package monitor

import (
	"net/http"
	"testing"

	"notify-bus/internal/model"
	"notify-bus/internal/provider"
)

func TestRefresh(t *testing.T) {
	m := Monitor{Name: "Guanabara", URL: "https://example.test/"}
	if m.Latest() != nil {
		t.Fatal("resultado antes da primeira consulta")
	}
	m.Check = func(_ *http.Client, url string) (model.Result, error) {
		if url != m.URL {
			t.Fatal(url)
		}
		return model.Result{}, provider.HTTPStatusError(403)
	}
	m.refresh(nil)
	first := m.Latest()
	if first.CheckedAt.IsZero() || first.Reason != "Falha ao consultar a Guanabara (HTTP 403)" {
		t.Fatal(first)
	}
	m.Check = func(*http.Client, string) (model.Result, error) {
		available := true
		return model.Result{Available: &available}, nil
	}
	m.refresh(nil)
	if r := m.Latest(); r.Reason != "" || r.Available == nil || !*r.Available || first.Available != nil {
		t.Fatal(r)
	}
}
