package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/jaros1av/final-project/internal/api"
	"github.com/jaros1av/final-project/internal/config"
)

type signinRequest struct {
	Password string `json:"password"`
}

func SigninHandler(conf config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req signinRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			api.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "ошибка обработки запроса"})
			return
		}

		if req.Password != conf.Password {
			api.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "неверный пароль"})
			return
		}

		token, err := api.GenerateToken(conf.Password)

		if err != nil {
			api.WriteJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}

		api.WriteJson(w, http.StatusOK, map[string]string{"token": token})
	}
}

func auth(conf config.Config, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if conf.Password == "" {
			next(w, r)
			return
		}

		cookie, err := r.Cookie("token")

		if err != nil || !api.ValidateToken(cookie.Value, conf.Password) {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}
