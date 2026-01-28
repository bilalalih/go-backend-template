package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/bilalalih/go-backend-template/internal/httpserver"
)

func Me(w http.ResponseWriter, r *http.Request) {
	uid := httpserver.UserID(r)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"user_id": uid,
	})
}
