package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/bilalalih/go-backend-template/pkg/jwtutil"
)

type loginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func Login(jwtSecret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req loginReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}

		// Demo auth (replace later with DB)
		if req.Username != "demo" || req.Password != "demo" {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}

		token, err := jwtutil.Sign("user_demo", jwtSecret, 24*time.Hour)
		if err != nil {
			http.Error(w, "failed to sign token", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": token,
			"token_type":   "bearer",
		})
	}
}
