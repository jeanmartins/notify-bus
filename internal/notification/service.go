package notification

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"

	"notify-bus/internal/model"
)

type Alert struct {
	Source, Route, Date, Link, Details string
}

type Notifier interface{ Send(Alert) error }

type Service struct {
	db     *sql.DB
	sender Notifier
}

func Open(path string, sender Notifier) (*Service, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS alerts(
 source TEXT, route TEXT, departure TEXT, sent INTEGER NOT NULL DEFAULT 0,
 PRIMARY KEY(source,route,departure))`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Service{db: db, sender: sender}, nil
}

func (s *Service) Close() error { return s.db.Close() }

// Watch processes each source in order, independently of the HTTP monitoring loop.
func (s *Service) Watch(a Alert) func(model.Result) {
	results := make(chan model.Result, 1)
	go func() {
		for r := range results {
			if err := s.process(a, r); err != nil {
				log.Printf("Notificação %s: %v", a.Source, err)
			}
		}
	}()
	return func(r model.Result) { results <- r }
}

func (s *Service) process(a Alert, r model.Result) error {
	if r.Available == nil {
		return nil
	}
	key := []any{a.Source, a.Route, a.Date}
	if !*r.Available {
		_, err := s.db.Exec("DELETE FROM alerts WHERE source=? AND route=? AND departure=?", key...)
		return err
	}
	_, err := s.db.Exec("INSERT OR IGNORE INTO alerts(source,route,departure) VALUES(?,?,?)", key...)
	if err != nil {
		return err
	}
	var sent bool
	if err = s.db.QueryRow("SELECT sent FROM alerts WHERE source=? AND route=? AND departure=?", key...).Scan(&sent); err != nil || sent {
		return err
	}
	if r.Trips != nil {
		a.Details = fmt.Sprintf(" · Viagens encontradas: %d", *r.Trips)
	}
	if r.TripDetails != "" {
		a.Details += "\nPrimeira opção: " + r.TripDetails
	}
	if err = s.sender.Send(a); err != nil {
		return err
	}
	_, err = s.db.Exec("UPDATE alerts SET sent=1 WHERE source=? AND route=? AND departure=?", key...)
	if err == nil {
		log.Printf("Notificação aceita pelo ntfy para %s", a.Source)
	}
	return err
}
