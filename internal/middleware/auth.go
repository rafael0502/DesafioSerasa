package middleware

import (
	"net/http"
	"strings"

	"github.com/rafael0502/DesafioSerasa/internal/repository"
)

type ScaleAuth struct {
	repo repository.Repository
}

func NewScaleAuth(repo repository.Repository) *ScaleAuth {
	return &ScaleAuth{repo: repo}
}

func (a *ScaleAuth) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := strings.TrimSpace(r.Header.Get("X-Scale-Auth"))
		if auth == "" {
			http.Error(w, "missing auth token", http.StatusUnauthorized)
			return
		}

		scale, err := a.repo.GetScaleByToken(auth)
		if err != nil || scale == nil || !scale.Authorized {
			http.Error(w, "unauthorized scale", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}
