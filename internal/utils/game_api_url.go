package utils

import (
	"net/http"
	"strings"
)

// GameAPIPath is where the game API is served
const GameAPIPath = "/api/LBP_XML"

// GameAPIURL is the game API's URL as the game reaches it: external when set, or else the scheme
// and host the request came in with. Behind a reverse proxy, the scheme is the one it reports in
// X-Forwarded-Proto
func GameAPIURL(external string, r *http.Request) string {
	if external != "" {
		return strings.TrimSuffix(external, "/")
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if forwarded := r.Header.Get("X-Forwarded-Proto"); forwarded == "http" || forwarded == "https" {
		scheme = forwarded
	}
	return scheme + "://" + r.Host + GameAPIPath
}
