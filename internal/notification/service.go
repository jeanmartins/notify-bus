package notification

import (
	"database/sql"
	"encoding/json"
	"errors"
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
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS trip_alerts(
 source TEXT, route TEXT, departure TEXT, trip_id TEXT NOT NULL,
 PRIMARY KEY(source,route,departure,trip_id))`)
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
	options := r.Options
	if !*r.Available {
		options = nil
	} else if len(options) == 0 {
		options = []model.Option{{}}
	}
	ids := make([]string, 0, len(options))
	seen := make(map[string]bool)
	for _, o := range options {
		ids = append(ids, o.ID)
	}
	active, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	// Only a confirmed disappearance rearms the alert for that option.
	_, err = s.db.Exec(`DELETE FROM trip_alerts WHERE source=? AND route=? AND departure=?
 AND trip_id NOT IN (SELECT value FROM json_each(?))`, a.Source, a.Route, a.Date, string(active))
	if err != nil {
		return err
	}
	var failures []error
	for _, o := range options {
		if seen[o.ID] {
			continue
		}
		seen[o.ID] = true
		if err := s.notifyOption(a, o); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func (s *Service) notifyOption(a Alert, o model.Option) error {
	key := []any{a.Source, a.Route, a.Date, o.ID}
	var sent bool
	err := s.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM trip_alerts
 WHERE source=? AND route=? AND departure=? AND trip_id=?)`, key...).Scan(&sent)
	if err != nil || sent {
		return err
	}
	if o.Details != "" {
		a.Details = "\n" + o.Details
	}
	if err = s.sender.Send(a); err != nil {
		return err
	}
	_, err = s.db.Exec("INSERT INTO trip_alerts(source,route,departure,trip_id) VALUES(?,?,?,?)", key...)
	if err == nil {
		log.Printf("Notificação aceita pelo ntfy para %s", a.Source)
	}
	return err
}
