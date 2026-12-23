package main

import (
	"net/url"
	"testing"
)

func TestSearchConfig(t *testing.T) {
	date, clickBus, guanabara, err := searchConfig("2028-02-29")
	if err != nil || date != "29/02/2028" {
		t.Fatal(date, err)
	}
	for key, raw := range map[string]string{"departureDate": clickBus, "departure_date": guanabara} {
		u, err := url.Parse(raw)
		if err != nil || u.Query().Get(key) != "2028-02-29" {
			t.Fatal(raw, err)
		}
	}
	for _, invalid := range []string{"", "2027-02-29", "23/12/2026", "2026-1-2"} {
		if _, _, _, err := searchConfig(invalid); err == nil {
			t.Errorf("data aceita: %q", invalid)
		}
	}
}
