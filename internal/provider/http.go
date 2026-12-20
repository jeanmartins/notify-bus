package provider

import (
	"fmt"
	"io"
	"net/http"
)

type HTTPStatusError int

func (status HTTPStatusError) Error() string {
	return fmt.Sprintf("HTTP %d", int(status))
}
func fetch(client *http.Client, url string, setHeaders func(*http.Request)) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	setHeaders(req)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, HTTPStatusError(resp.StatusCode)
	}
	const limit = 8 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, fmt.Errorf("Resposta excedeu 8 MiB")
	}
	return data, nil
}
