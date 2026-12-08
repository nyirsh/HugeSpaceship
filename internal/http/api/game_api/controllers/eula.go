package controllers

import (
	"net/http"

	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
)

const eulaText = `
HugeSpaceship is licensed under the Apache License, Version 2.0
A copy of this license can be found at https://www.apache.org/licenses/LICENSE-2.0
`

func EulaHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(200)
		w.Write([]byte(eulaText))
	}
}

// AnnounceHandler sends the announcement the game shows players after they log in, as it is set
// now. If it's an empty string then the client won't see it
func AnnounceHandler(announcement *utils.Live[string]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(200)
		w.Write([]byte(announcement.Load()))
	}
}
