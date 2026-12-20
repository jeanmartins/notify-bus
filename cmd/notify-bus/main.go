package main

import (
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"

	"notify-bus/internal/api"
	"notify-bus/internal/monitor"
	"notify-bus/internal/notification"
	"notify-bus/internal/provider"
)

const (
	departure    = "2026-12-23"
	route        = "Fortaleza → Itapipoca"
	clickBusURL  = "https://www.clickbus.com.br/onibus/fortaleza-ce-todos/itapipoca-ce?departureDate=" + departure + "&isMulti=true"
	guanabaraURL = "https://viajeguanabara.com.br/api/search/services/?departure_date=" + departure + "&destination=ITAPIPOCA%20-%20CE&origin=FORTALEZA%20-%20CE%20-%20TODOS&passengers=1:2"
	interval     = time.Minute
)

func main() {
	test := flag.Bool("test-notification", false, "Envia um teste ao ntfy e encerra")
	flag.Parse()
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Fatal("Não foi possível ler .env")
	}
	enabled, err := strconv.ParseBool(env("NTFY_ENABLED", "false"))
	if err != nil {
		log.Fatal("NTFY_ENABLED inválido")
	}
	var sender *notification.Ntfy
	if enabled || *test {
		sender, err = notification.NewNtfy(env("NTFY_SERVER", "https://ntfy.sh"), os.Getenv("NTFY_TOPIC"), env("NTFY_PRIORITY", "urgent"))
		if err != nil {
			log.Fatal(err)
		}
	}
	if *test {
		if err := sender.Test(); err != nil {
			log.Fatal(err)
		}
		log.Print("Teste aceito pelo ntfy")
		return
	}
	if err := run(sender); err != nil {
		log.Fatal(err)
	}
}

func run(sender *notification.Ntfy) error {
	listener, err := net.Listen("tcp", "localhost:8080")
	if err != nil {
		return err
	}
	defer listener.Close()
	clickBus := monitor.Monitor{Name: "ClickBus", URL: clickBusURL, Check: provider.ClickBus}
	guanabara := monitor.Monitor{Name: "Guanabara", URL: guanabaraURL, Check: provider.Guanabara}
	if sender != nil {
		date, err := time.Parse(time.DateOnly, departure)
		if err != nil {
			return err
		}
		alerts, err := notification.Open(env("DATABASE_PATH", "./data/notify-bus.db"), sender)
		if err != nil {
			return err
		}
		defer alerts.Close()
		clickBus.OnResult = alerts.Watch(notification.Alert{Source: clickBus.Name, Route: route, Date: date.Format("02/01/2006"), Link: clickBusURL})
		guanabara.OnResult = alerts.Watch(notification.Alert{Source: guanabara.Name, Route: route, Date: date.Format("02/01/2006"), Link: "https://viajeguanabara.com.br/"})
		log.Print("Notificações ntfy ativadas")
	}
	client := &http.Client{Timeout: 15 * time.Second}
	go clickBus.Run(client, interval)
	go guanabara.Run(client, interval)
	server := http.Server{Handler: api.New(clickBus.Latest, guanabara.Latest), ReadHeaderTimeout: 5 * time.Second}
	log.Print("http://localhost:8080/viagens")
	return server.Serve(listener)
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
