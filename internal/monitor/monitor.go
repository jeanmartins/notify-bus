package monitor

import (
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"notify-bus/internal/model"
	"notify-bus/internal/provider"
)

type Check func(*http.Client, string) (model.Result, error)

type Monitor struct {
	Name     string
	URL      string
	Check    Check
	OnResult func(model.Result)
	latest   atomic.Pointer[model.Result]
}

func (m *Monitor) Latest() *model.Result { return m.latest.Load() }

func (m *Monitor) Run(client *http.Client, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		m.refresh(client)
		<-ticker.C
	}
}

func (m *Monitor) refresh(client *http.Client) {
	r, err := m.Check(client, m.URL)
	if err != nil {
		log.Printf("%s: %v", m.Name, err)
		r.Reason = "Falha ao consultar a " + m.Name
		if status, ok := err.(provider.HTTPStatusError); ok {
			r.Reason += " (" + status.Error() + ")"
		}
	}
	r.CheckedAt = time.Now().UTC()
	m.latest.Store(&r)
	if m.OnResult != nil {
		m.OnResult(r)
	}
}
