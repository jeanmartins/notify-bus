package api

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"notify-bus/internal/model"
)

func TestCombined(t *testing.T) {
	yes, no := true, false
	for _, tc := range []struct {
		a, b *bool
		want string
	}{
		{nil, &yes, "true"}, {&yes, nil, "true"}, {&no, &no, "false"}, {nil, &no, "null"}, {nil, nil, "null"},
	} {
		handler := New(func() *model.Result { return &model.Result{Available: tc.a} }, func() *model.Result { return &model.Result{Available: tc.b} })
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", "/viagens", nil))
		var data map[string]json.RawMessage
		if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil || string(data["viagens_disponiveis"]) != tc.want || data["clickbus"] == nil || data["guanabara"] == nil {
			t.Fatal(w.Body.String())
		}
	}
}

func TestEndpoints(t *testing.T) {
	found := true
	trips := 0
	for _, tc := range []struct {
		path   string
		r      *model.Result
		status int
	}{
		{"/clickbus", nil, 503},
		{"/clickbus", &model.Result{}, 502},
		{"/clickbus", &model.Result{Found: &found}, 200},
		{"/guanabara", &model.Result{}, 502},
		{"/guanabara", &model.Result{Trips: &trips}, 200},
	} {
		latest := func() *model.Result { return tc.r }
		w := httptest.NewRecorder()
		New(latest, latest).ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.status || !json.Valid(w.Body.Bytes()) {
			t.Fatal(tc.path, w.Code, w.Body.String())
		}
	}
}
