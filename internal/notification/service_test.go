package notification

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"notify-bus/internal/model"
)

type fakeSender struct{ calls int }

func (s *fakeSender) Send(a Alert) error {
	s.calls++
	if s.calls == 1 {
		return fmt.Errorf("indisponível")
	}
	return nil
}

func TestPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", "db")
	sender := &fakeSender{}
	open := func() *Service {
		s, err := Open(path, sender)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := open()
	a := Alert{Source: "ClickBus", Route: "Fortaleza → Itapipoca", Date: "23/12/2026"}
	yes, no := true, false
	check := func(value *bool, want int) {
		t.Helper()
		if err := s.process(a, model.Result{Available: value}); err != nil {
			t.Fatal(err)
		}
		if sender.calls != want {
			t.Fatalf("envios %d, esperado %d", sender.calls, want)
		}
	}
	check(nil, 0)
	if err := s.process(a, model.Result{Available: &yes}); err == nil {
		t.Fatal("esperava falha")
	}
	s.Close()
	s = open()
	check(&yes, 2)
	check(nil, 2)
	check(&yes, 2)
	s.Close()
	s = open()
	defer s.Close()
	check(&yes, 2)
	check(&no, 2)
	check(&yes, 3)
	a.Source = "Guanabara"
	check(&yes, 4)
	a.Date = "26/12/2026"
	check(&yes, 5)
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestNtfy(t *testing.T) {
	n, err := NewNtfy("https://example.test", "test-topic", "urgent")
	if err != nil {
		t.Fatal(err)
	}
	status := 200
	n.client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if r.Method != "POST" || r.URL.Path != "/" || body["priority"] != float64(5) || body["topic"] != "test-topic" || body["click"] != "https://example.test/trips" {
			t.Fatal(body)
		}
		w := httptest.NewRecorder()
		w.WriteHeader(status)
		return w.Result(), nil
	})
	a := Alert{Link: "https://example.test/trips"}
	if err := n.Send(a); err != nil {
		t.Fatal(err)
	}
	status = 429
	if err := n.Send(a); err == nil {
		t.Fatal("esperava falha")
	}
}

func TestIndependentTrips(t *testing.T) {
	sender := &fakeSender{calls: 1}
	s, err := Open(":memory:", sender)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	check := func(want int, ids ...string) {
		t.Helper()
		yes := true
		r := model.Result{Available: &yes}
		for _, id := range ids {
			r.Options = append(r.Options, model.Option{ID: id})
		}
		if err := s.process(Alert{}, r); err != nil || sender.calls != want+1 {
			t.Fatal(err, sender.calls)
		}
	}
	check(1, "A")
	check(2, "A", "B")
	check(2, "B", "A", "A")
	check(2, "B")
	check(3, "B", "A")
	check(4, "B", "C")
}
