package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"notify-bus/internal/model"
)

func guanabaraHeaders(req *http.Request) {
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/jxl,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7")
	req.Header.Set("Accept-Language", "pt-BR,pt;q=0.9,ja;q=0.8,en-US;q=0.7,en;q=0.6,es;q=0.5")
	req.Header.Set("Cache-Control", "max-age=0")
	req.Header.Set("DNT", "1")
	req.Header.Set("Priority", "u=0, i")
	req.Header.Set("Sec-Ch-Ua", `"Google Chrome";v="159", "Not/A)Brand";v="8", "Chromium";v="159"`)
	req.Header.Set("Sec-Ch-Ua-Mobile", "?0")
	req.Header.Set("Sec-Ch-Ua-Platform", `"Windows"`)
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Sec-Fetch-User", "?1")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
}
func Guanabara(client *http.Client, url string) (model.Result, error) {
	data, err := fetch(client, url, guanabaraHeaders)
	if err != nil {
		return model.Result{}, err
	}
	var response struct {
		Trips []struct {
			ID     int64  `json:"trip_id"`
			Class  string `json:"class_of_service"`
			Origin struct {
				Location string `json:"location"`
				DateTime string `json:"date_time"`
			} `json:"origin"`
			Total  float64 `json:"total"`
			Routes []struct {
				Seats *int `json:"available_seats"`
			} `json:"routes"`
		} `json:"trips"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return model.Result{}, err
	}
	if response.Trips == nil {
		return model.Result{}, fmt.Errorf("campo trips ausente ou nulo")
	}
	count := len(response.Trips)
	available := count > 0
	r := model.Result{Trips: &count, Available: &available}
	for _, trip := range response.Trips {
		var details []string
		if departure, err := time.Parse("2006-01-02T15:04:05", trip.Origin.DateTime); err == nil {
			details = append(details, "Saída "+departure.Format("15:04"))
		}
		for _, field := range []string{trip.Origin.Location, trip.Class} {
			if field != "" {
				details = append(details, field)
			}
		}
		id := strings.Join(details, "|")
		if trip.ID != 0 {
			id = fmt.Sprintf("%d|%s", trip.ID, trip.Class)
		}
		if len(trip.Routes) == 1 && trip.Routes[0].Seats != nil {
			details = append(details, fmt.Sprintf("Assentos: %d", *trip.Routes[0].Seats))
		}
		if trip.Total > 0 {
			details = append(details, strings.Replace(fmt.Sprintf("R$ %.2f", trip.Total), ".", ",", 1))
		}
		r.Options = append(r.Options, model.Option{ID: id, Details: strings.Join(details, " · ")})
	}
	return r, nil
}
