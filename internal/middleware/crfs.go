package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

var (
	tokenStore = make(map[string]time.Time)
	mu         sync.Mutex
	tokenTTL   = 1 * time.Hour
)

func GerarToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := hex.EncodeToString(b)

	mu.Lock()
	tokenStore[token] = time.Now().Add(tokenTTL)
	mu.Unlock()

	return token, nil
}

func CSRFToken(w http.ResponseWriter, r *http.Request) {
	token, err := GerarToken()
	if err != nil {
		http.Error(w, `{"erro":"falha ao gerar token"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"csrf_token": token})
}

func ValidarCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}

		token := r.Header.Get("X-CSRF-Token")
		if token == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			json.NewEncoder(w).Encode(map[string]string{"erro": "token CSRF ausente"})
			return
		}

		mu.Lock()
		expira, existe := tokenStore[token]
		if existe && time.Now().Before(expira) {
			delete(tokenStore, token)
		} else {
			existe = false
		}
		mu.Unlock()

		if !existe {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			json.NewEncoder(w).Encode(map[string]string{"erro": "token CSRF inválido ou expirado"})
			return
		}

		next.ServeHTTP(w, r)
	})
}

func LimparTokensExpirados() {
	mu.Lock()
	defer mu.Unlock()
	agora := time.Now()
	for t, exp := range tokenStore {
		if agora.After(exp) {
			delete(tokenStore, t)
		}
	}
}
