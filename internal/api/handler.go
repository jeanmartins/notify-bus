package api

import (
	"encoding/json"
	"net/http"

	"notify-bus/internal/model"
)

type latestResult func() *model.Result

func New(clickBus, guanabara latestResult) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /clickbus", endpoint(clickBus))
	mux.HandleFunc("GET /guanabara", endpoint(guanabara))
	mux.HandleFunc("GET /viagens", combined(clickBus, guanabara))
	return mux
}

func endpoint(latest latestResult) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		r := latest()
		if r == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{"motivo": "Primeira consulta em andamento"})
			return
		}
		if r.Found == nil && r.Trips == nil {
			w.WriteHeader(http.StatusBadGateway)
		}
		json.NewEncoder(w).Encode(r)
	}
}

func combined(clickBus, guanabara latestResult) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		a, b := clickBus(), guanabara()

		available := model.Availability(a, b)
		json.NewEncoder(w).Encode(map[string]any{"clickbus": a, "guanabara": b, "viagens_disponiveis": available})
	}
}
