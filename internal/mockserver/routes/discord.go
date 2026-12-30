package routes

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gorilla/mux"
)

// RegisterDiscordRoute stands in for Discord's create-message API.
func RegisterDiscordRoute(r *mux.Router) {
	r.HandleFunc("/discord/channels/{channelId}/messages", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		fmt.Printf("[mock] discord message: %s\n", body)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"id": "mock-discord-message"})
	}).Methods("POST")
}
