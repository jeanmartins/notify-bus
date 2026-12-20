package provider

import (
	"encoding/json"
	"fmt"
	"net/http"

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
		Trips []struct{} `json:"trips"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return model.Result{}, err
	}
	if response.Trips == nil {
		return model.Result{}, fmt.Errorf("campo trips ausente ou nulo")
	}
	count := len(response.Trips)
	available := count > 0
	return model.Result{Trips: &count, Available: &available}, nil
}
