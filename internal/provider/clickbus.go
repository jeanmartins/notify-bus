package provider

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/net/html"

	"notify-bus/internal/model"
)

func isNoTripsNotice(n *html.Node) bool {
	switch n.Data {
	case "p":
		return strings.Contains(elementText(n), "Essa linha não tem viagens")
	case "h2":
		return strings.Contains(elementText(n), "Tente outra data ou cidade")
	}
	return false
}

func browserPath() (string, error) {
	if path := os.Getenv("CHROME_PATH"); path != "" {
		return path, nil
	}
	home, _ := os.UserHomeDir()
	for _, name := range []string{
		filepath.Join(home, ".local/share/notify-bus/chrome-headless-shell-linux64/chrome-headless-shell"),
		"chrome-headless-shell", "google-chrome", "chromium", "chromium-browser",
	} {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("Chrome não encontrado, configure CHROME_PATH")
}

func ClickBus(_ *http.Client, url string) (model.Result, error) {
	browser, err := browserPath()
	if err != nil {
		return model.Result{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, browser, "--headless", "--disable-gpu", "--virtual-time-budget=20000", "--dump-dom", url).Output()
	if ctx.Err() != nil {
		return model.Result{}, ctx.Err()
	}
	if err != nil {
		return model.Result{}, fmt.Errorf("renderização da ClickBus: %w", err)
	}
	return parseClickBus(data)
}

func parseClickBus(data []byte) (model.Result, error) {
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return model.Result{}, err
	}
	var found, hasTrips bool
	var visit func(*html.Node, bool, bool)
	visit = func(n *html.Node, inResults, inDiv bool) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "script", "style", "template", "noscript":
				return
			}
			for _, attr := range n.Attr {
				if attr.Key != "data-testid" {
					continue
				}
				switch attr.Val {
				case "search-results":
					inResults = true
				case "search-item-container":
					if inResults {
						hasTrips = true
					}
				}
			}
			if inResults && n.Data == "div" {
				inDiv = true
			}
			if inDiv && isNoTripsNotice(n) {
				found = true
				return
			}
		}
		for child := n.FirstChild; child != nil && !found; child = child.NextSibling {
			visit(child, inResults, inDiv)
		}
	}
	visit(doc, false, false)
	r := model.Result{Found: &found}
	// A página também mostra cartões de outras datas quando não há viagens.
	if found || hasTrips {
		available := !found
		r.Available = &available
	} else {
		r.Reason = "Resultados da ClickBus não confirmados na página renderizada"
	}
	return r, nil
}

func elementText(n *html.Node) string {
	var text strings.Builder
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.TextNode {
			text.WriteString(node.Data)
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(n)
	return strings.Join(strings.Fields(text.String()), " ")
}
