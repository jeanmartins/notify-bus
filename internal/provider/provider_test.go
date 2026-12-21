package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type testTransport http.HandlerFunc

func (handle testTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	w := httptest.NewRecorder()
	handle(w, req)
	return w.Result(), nil
}

func TestClickBus(t *testing.T) {
	const results = `<section data-testid="search-results">`
	const trip = `<div data-testid="search-item-container">R$ 44,71</div>`
	const heading = `<div><h2>Tente outra data ou cidade</h2></div>`
	const notice = `<div><p>Essa linha <strong>não tem viagens</strong> quarta-feira, 23 de dezembro</p></div>`
	for _, tc := range []struct {
		body, want string
		found      bool
	}{
		{results + heading, "false", true},
		{results + trip + heading, "false", true},
		{heading + results + trip, "true", false},
		{results + "<div><h2>Viagens disponíveis</h2></div>" + trip, "true", false},
		{results + notice + trip, "false", true},
		{results + trip, "true", false},
		{notice + results + trip, "true", false},
		{results + trip + notice, "false", true},
		{`<script>Essa linha não tem viagens {weekday}</script>`, "null", false},
		{results + "<div>Carregando</div>", "null", false},
		{trip, "null", false},
	} {
		r, err := parseClickBus([]byte(tc.body))
		value, _ := json.Marshal(r.Available)
		if err != nil || string(value) != tc.want || r.Found == nil || *r.Found != tc.found {
			t.Errorf("%s: %s %v", tc.body, value, err)
		}
	}
}

func TestGuanabara(t *testing.T) {
	for _, tc := range []struct {
		body, want string
		status     int
	}{
		{`{"suggestion":[{}],"trips":[]}`, "false", 200},
		{`{"trips":[{"trip_id":386554525}]}`, "true", 200},
		{`{}`, "null", 502},
		{`{"trips":null}`, "null", 502},
		{`invalid`, "null", 502},
	} {
		t.Run(tc.body, func(t *testing.T) {
			client := &http.Client{Transport: testTransport(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Sec-Fetch-Mode") != "navigate" || r.Header.Get("Cookie") != "" || !strings.Contains(r.Header.Get("Accept"), "*/*") {
					t.Error("Cabeçalhos da Guanabara inválidos")
				}
				fmt.Fprint(w, tc.body)
			})}
			r, err := Guanabara(client, "https://example.test/")
			if (err != nil) != (tc.status == 502) {
				t.Fatal(err)
			}
			value, err := json.Marshal(r.Available)
			if err != nil || string(value) != tc.want {
				t.Fatal(string(value), err)
			}
		})
	}
}

func TestGuanabaraDetails(t *testing.T) {
	client := &http.Client{Transport: testTransport(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"trips":[{"origin":{"date_time":"2026-12-23T17:30:00"},"total":52.23,"routes":[{"available_seats":5}]}]}`)
	})}
	r, err := Guanabara(client, "https://example.test/")
	if err != nil || len(r.Options) != 1 || r.Options[0].Details != "Saída 17:30 · Assentos: 5 · R$ 52,23" {
		t.Fatal(r.Options, err)
	}
}

func TestClickBusOptions(t *testing.T) {
	card := func(hour, class, price string) string {
		return fmt.Sprintf(`<div data-testid="search-item-container"><div data-slot="travel-company-logo"><img alt="Guanabara"></div>
 <time datetime="%s"></time><span>Fortaleza</span><time datetime="15:32"></time>
 <div data-slot="seat-class"><img alt="%s"></div>R$ %s</div>`, hour, class, price)
	}
	r, err := parseClickBus([]byte(`<section data-testid="search-results">` + card("12:30", "Leito", "66") + card("12:30", "Executivo", "45") + card("14:30", "Leito", "66") + card("12:30", "Leito", "70") + "</section>"))
	if err != nil || len(r.Options) != 4 {
		t.Fatal(err, r)
	}
	opts := r.Options
	if opts[0].ID == opts[1].ID || opts[0].ID == opts[2].ID || opts[0].ID != opts[3].ID {
		t.Fatal(opts)
	}
}
