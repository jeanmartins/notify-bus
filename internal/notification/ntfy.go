package notification

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type Ntfy struct {
	server, topic string
	priority      int
	client        *http.Client
}

func NewNtfy(server, topic, priority string) (*Ntfy, error) {
	u, err := url.Parse(server)
	if err != nil || u.Hostname() == "" || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("NTFY_SERVER deve ser uma URL HTTPS")
	}
	if !regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`).MatchString(topic) {
		return nil, fmt.Errorf("NTFY_TOPIC ausente ou inválido")
	}
	level := map[string]int{"min": 1, "low": 2, "default": 3, "high": 4, "urgent": 5}[priority]
	if level == 0 {
		return nil, fmt.Errorf("NTFY_PRIORITY inválida")
	}
	return &Ntfy{server: strings.TrimRight(server, "/") + "/", topic: topic, priority: level, client: &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func (n *Ntfy) Send(alert Alert) error {
	return n.publish("Passagem disponível · "+alert.Source, alert.Route+"\n"+alert.Date+alert.Details+"\nToque para consultar a passagem.", alert.Link)
}

func (n *Ntfy) Test() error {
	return n.publish("Notify Bus · Teste", "As notificações estão funcionando.", "")
}

func (n *Ntfy) publish(title, message, link string) error {
	payload, err := json.Marshal(map[string]any{
		"topic": n.topic, "priority": n.priority, "tags": []string{"bus"},
		"title": title, "message": message, "click": link,
	})
	if err != nil {
		return err
	}
	resp, err := n.client.Post(n.server, "application/json", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("falha de conexão com ntfy")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("ntfy HTTP %d", resp.StatusCode)
	}
	return nil
}
