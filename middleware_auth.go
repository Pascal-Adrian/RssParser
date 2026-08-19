package main

import (
	"net/http"

	"github.com/Pascal-Adrian/RssParser/internal/auth"
	"github.com/Pascal-Adrian/RssParser/internal/database"
)

type authedHandler func(w http.ResponseWriter, r *http.Request, user database.User)

func (apiCfg *apiConfig) MiddlewareAuth(next authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey, err := auth.GetApiKey(r.Header)
		if err != nil {
			respondWithError(w, 403, "Unauthorized: missing or invalid API key")
			return
		}

		user, err := apiCfg.DB.GetUserByApiKey(r.Context(), apiKey)
		if err != nil {
			respondWithError(w, 404, "User not found")
			return
		}

		next(w, r, user)
	}
}
