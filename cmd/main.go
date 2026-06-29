package main

import (
	"log"
	"net/http"
	"strings"
	"time"

	"banco-api/internal/db"
	"banco-api/internal/handlers"
	"banco-api/internal/middleware"
)

func main() {
	database := db.Conectar()
	defer database.Close()

	h := &handlers.Handler{DB: database}

	go func() {
		for range time.Tick(30 * time.Minute) {
			middleware.LimparTokensExpirados()
		}
	}()

	mux := http.NewServeMux()

	mux.HandleFunc("/csrf-token", middleware.CSRFToken)
	mux.Handle("/conta/", middleware.ValidarCSRF(http.HandlerFunc(rotearConta(h))))

	log.Println("Servidor iniciado em http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

func rotearConta(h *handlers.Handler) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/conta")
		path = strings.Trim(path, "/")
		partes := strings.Split(path, "/")

		if path == "" && r.Method == http.MethodPost {
			h.CriarConta(w, r)
			return
		}

		if len(partes) == 1 && partes[0] == "transferencia" && r.Method == http.MethodPost {
			h.Transferir(w, r)
			return
		}

		if len(partes) >= 1 {
			switch {
			case len(partes) == 1 && r.Method == http.MethodDelete:
				h.FecharConta(w, r)
				return
			case len(partes) == 2 && partes[1] == "saldo" && r.Method == http.MethodGet:
				h.ConsultarSaldo(w, r)
				return
			case len(partes) == 2 && partes[1] == "deposito" && r.Method == http.MethodPost:
				h.Depositar(w, r)
				return
			case len(partes) == 2 && partes[1] == "saque" && r.Method == http.MethodPost:
				h.Sacar(w, r)
				return
			}
		}

		http.Error(w, `{"erro":"rota não encontrada"}`, http.StatusNotFound)
	}
}
