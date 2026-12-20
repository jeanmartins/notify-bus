package main

import (
	"log"
	"net/http"
	"time"

	"notify-bus/internal/api"
	"notify-bus/internal/monitor"
	"notify-bus/internal/provider"
)

const (
	clickBusURL  = "https://www.clickbus.com.br/onibus/fortaleza-ce-todos/itapipoca-ce?departureDate=2026-12-23&isMulti=true"
	guanabaraURL = "https://viajeguanabara.com.br/api/search/services/?departure_date=2026-12-23&destination=ITAPIPOCA%20-%20CE&origin=FORTALEZA%20-%20CE%20-%20TODOS&passengers=1:2"
	interval     = time.Minute
)

func main() {
	client := &http.Client{Timeout: 15 * time.Second}
	clickBus := monitor.Monitor{Name: "ClickBus", URL: clickBusURL, Check: provider.ClickBus}
	guanabara := monitor.Monitor{Name: "Guanabara", URL: guanabaraURL, Check: provider.Guanabara}
	go clickBus.Run(client, interval)
	go guanabara.Run(client, interval)
	mux := api.New(clickBus.Latest, guanabara.Latest)
	log.Print("http://localhost:8080/viagens")
	server := http.Server{Addr: "localhost:8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Print("http://localhost:8080/clickbus")
	log.Print("http://localhost:8080/guanabara")
	log.Fatal(server.ListenAndServe())
}
