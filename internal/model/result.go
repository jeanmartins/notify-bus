package model

import (
	"time"
)

type Result struct {
	TripDetails string    `json:"-"`
	CheckedAt   time.Time `json:"verificado_em"`
	Found       *bool     `json:"frase_no_html,omitempty"`
	Trips       *int      `json:"total_viagens,omitempty"`
	Available   *bool     `json:"viagens_disponiveis"`
	Reason      string    `json:"motivo,omitempty"`
}

// Availability returns nil when no source confirms a trip and some results are unknown.
func Availability(results ...*Result) *bool {
	var available *bool
	unknown := false
	for _, r := range results {
		if r == nil || r.Available == nil {
			unknown = true
			continue
		}
		if *r.Available {
			return r.Available
		}
		available = r.Available
	}
	if unknown {
		return nil
	}
	return available
}
