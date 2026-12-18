// Package apiclient calls the golib-api HTTP server.
package apiclient

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// httpClient is shared so connections are reused; its Timeout covers the
// whole exchange, body included, so a stuck server cannot hang the CLI.
var httpClient = NewClient()

// maxBody caps how much of a response is decoded, so a broken server
// cannot fill memory within the timeout.
const maxBody = 1 << 20

type Book struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	Available int    `json:"available"`
}

// ListBooks fetches GET <baseURL>/books.
func ListBooks(baseURL string) ([]Book, error) {
	target, err := url.JoinPath(baseURL, "books")
	if err != nil {
		return nil, err
	}
	resp, err := httpClient.Get(target)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", target, resp.Status)
	}
	var books []Book
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(&books); err != nil {
		return nil, fmt.Errorf("GET %s: đọc JSON: %w", target, err)
	}
	return books, nil
}
