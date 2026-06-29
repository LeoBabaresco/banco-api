package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"banco-api/internal/models"
)

type Handler struct {
	DB *sql.DB
}

func responder(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func extrairID(r *http.Request, posicao int) (int, error) {
	partes := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(partes) <= posicao {
		return 0, sql.ErrNoRows
	}
	return strconv.Atoi(partes[posicao])
}

// POST /conta
func (h *Handler) CriarConta(w http.ResponseWriter, r *http.Request) {
	var req models.CriarContaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responder(w, http.StatusBadRequest, models.Response{Erro: "JSON inválido"})
		return
	}

	switch req.Tipo {
	case models.TipoPessoaFisica:
		if req.NomeCompleto == "" || req.Email == "" {
			responder(w, http.StatusBadRequest, models.Response{Erro: "nome_completo e email são obrigatórios"})
			return
		}
		var pf models.PessoaFisica
		err := h.DB.QueryRow(
			`INSERT INTO pessoa_fisica (renda_mensal, idade, nome_completo, celular, email, categoria, saldo)
			 VALUES ($1,$2,$3,$4,$5,$6,0) RETURNING id, renda_mensal, idade, nome_completo, celular, email, categoria, saldo`,
			req.RendaMensal, req.Idade, req.NomeCompleto, req.Celular, req.Email, req.Categoria,
		).Scan(&pf.ID, &pf.RendaMensal, &pf.Idade, &pf.NomeCompleto, &pf.Celular, &pf.Email, &pf.Categoria, &pf.Saldo)
		if err != nil {
			responder(w, http.StatusInternalServerError, models.Response{Erro: "Erro ao criar conta: " + err.Error()})
			return
		}
		responder(w, http.StatusCreated, models.Response{Mensagem: "Conta pessoa física criada", Dados: pf})

	case models.TipoPessoaJuridica:
		if req.NomeFantasia == "" || req.EmailCorporativo == "" {
			responder(w, http.StatusBadRequest, models.Response{Erro: "nome_fantasia e email_corporativo são obrigatórios"})
			return
		}
		var pj models.PessoaJuridica
		err := h.DB.QueryRow(
			`INSERT INTO pessoa_juridica (faturamento, idade, nome_fantasia, celular, email_corporativo, categoria, saldo)
			 VALUES ($1,$2,$3,$4,$5,$6,0) RETURNING id, faturamento, idade, nome_fantasia, celular, email_corporativo, categoria, saldo`,
			req.Faturamento, req.Idade, req.NomeFantasia, req.Celular, req.EmailCorporativo, req.Categoria,
		).Scan(&pj.ID, &pj.Faturamento, &pj.Idade, &pj.NomeFantasia, &pj.Celular, &pj.EmailCorporativo, &pj.Categoria, &pj.Saldo)
		if err != nil {
			responder(w, http.StatusInternalServerError, models.Response{Erro: "Erro ao criar conta: " + err.Error()})
			return
		}
		responder(w, http.StatusCreated, models.Response{Mensagem: "Conta pessoa jurídica criada", Dados: pj})

	default:
		responder(w, http.StatusBadRequest, models.Response{Erro: `tipo deve ser "fisica" ou "juridica"`})
	}
}

// GET /conta/{id}/saldo
func (h *Handler) ConsultarSaldo(w http.ResponseWriter, r *http.Request) {
	id, err := extrairID(r, 1)
	if err != nil {
		responder(w, http.StatusBadRequest, models.Response{Erro: "ID inválido"})
		return
	}
	tipo := models.TipoConta(r.URL.Query().Get("tipo"))

	var saldo float64
	var nome string

	switch tipo {
	case models.TipoPessoaFisica:
		err = h.DB.QueryRow(`SELECT nome_completo, saldo FROM pessoa_fisica WHERE id=$1`, id).Scan(&nome, &saldo)
	case models.TipoPessoaJuridica:
		err = h.DB.QueryRow(`SELECT nome_fantasia, saldo FROM pessoa_juridica WHERE id=$1`, id).Scan(&nome, &saldo)
	default:
		responder(w, http.StatusBadRequest, models.Response{Erro: `query param "tipo" deve ser "fisica" ou "juridica"`})
		return
	}

	if err == sql.ErrNoRows {
		responder(w, http.StatusNotFound, models.Response{Erro: "Conta não encontrada"})
		return
	}
	if err != nil {
		responder(w, http.StatusInternalServerError, models.Response{Erro: err.Error()})
		return
	}

	responder(w, http.StatusOK, models.Response{
		Dados: map[string]interface{}{"id": id, "nome": nome, "saldo": saldo},
	})
}

// POST /conta/{id}/deposito
func (h *Handler) Depositar(w http.ResponseWriter, r *http.Request) {
	id, err := extrairID(r, 1)
	if err != nil {
		responder(w, http.StatusBadRequest, models.Response{Erro: "ID inválido"})
		return
	}

	var req models.DepositoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responder(w, http.StatusBadRequest, models.Response{Erro: "JSON inválido"})
		return
	}
	if req.Valor <= 0 {
		responder(w, http.StatusBadRequest, models.Response{Erro: "Valor deve ser positivo"})
		return
	}

	var table string
	switch req.Tipo {
	case models.TipoPessoaFisica:
		table = "pessoa_fisica"
	case models.TipoPessoaJuridica:
		table = "pessoa_juridica"
	default:
		responder(w, http.StatusBadRequest, models.Response{Erro: `tipo deve ser "fisica" ou "juridica"`})
		return
	}

	var novoSaldo float64
	err = h.DB.QueryRow(
		`UPDATE `+table+` SET saldo = saldo + $1 WHERE id = $2 RETURNING saldo`,
		req.Valor, id,
	).Scan(&novoSaldo)
	if err == sql.ErrNoRows {
		responder(w, http.StatusNotFound, models.Response{Erro: "Conta não encontrada"})
		return
	}
	if err != nil {
		responder(w, http.StatusInternalServerError, models.Response{Erro: err.Error()})
		return
	}

	responder(w, http.StatusOK, models.Response{
		Mensagem: "Depósito realizado",
		Dados:    map[string]interface{}{"novo_saldo": novoSaldo},
	})
}

// POST /conta/{id}/saque
func (h *Handler) Sacar(w http.ResponseWriter, r *http.Request) {
	id, err := extrairID(r, 1)
	if err != nil {
		responder(w, http.StatusBadRequest, models.Response{Erro: "ID inválido"})
		return
	}

	var req models.SaqueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responder(w, http.StatusBadRequest, models.Response{Erro: "JSON inválido"})
		return
	}
	if req.Valor <= 0 {
		responder(w, http.StatusBadRequest, models.Response{Erro: "Valor deve ser positivo"})
		return
	}

	var table string
	switch req.Tipo {
	case models.TipoPessoaFisica:
		table = "pessoa_fisica"
	case models.TipoPessoaJuridica:
		table = "pessoa_juridica"
	default:
		responder(w, http.StatusBadRequest, models.Response{Erro: `tipo deve ser "fisica" ou "juridica"`})
		return
	}

	tx, err := h.DB.Begin()
	if err != nil {
		responder(w, http.StatusInternalServerError, models.Response{Erro: err.Error()})
		return
	}
	defer tx.Rollback()

	var saldoAtual float64
	err = tx.QueryRow(`SELECT saldo FROM `+table+` WHERE id=$1 FOR UPDATE`, id).Scan(&saldoAtual)
	if err == sql.ErrNoRows {
		responder(w, http.StatusNotFound, models.Response{Erro: "Conta não encontrada"})
		return
	}
	if err != nil {
		responder(w, http.StatusInternalServerError, models.Response{Erro: err.Error()})
		return
	}
	if saldoAtual < req.Valor {
		responder(w, http.StatusUnprocessableEntity, models.Response{Erro: "Saldo insuficiente"})
		return
	}

	var novoSaldo float64
	err = tx.QueryRow(
		`UPDATE `+table+` SET saldo = saldo - $1 WHERE id = $2 RETURNING saldo`,
		req.Valor, id,
	).Scan(&novoSaldo)
	if err != nil {
		responder(w, http.StatusInternalServerError, models.Response{Erro: err.Error()})
		return
	}

	if err = tx.Commit(); err != nil {
		responder(w, http.StatusInternalServerError, models.Response{Erro: err.Error()})
		return
	}

	responder(w, http.StatusOK, models.Response{
		Mensagem: "Saque realizado",
		Dados:    map[string]interface{}{"novo_saldo": novoSaldo},
	})
}

// POST /conta/transferencia
func (h *Handler) Transferir(w http.ResponseWriter, r *http.Request) {
	var req models.TransferenciaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responder(w, http.StatusBadRequest, models.Response{Erro: "JSON inválido"})
		return
	}
	if req.Valor <= 0 {
		responder(w, http.StatusBadRequest, models.Response{Erro: "Valor deve ser positivo"})
		return
	}

	tabelaOrigem := tabelaPorTipo(req.TipoOrigem)
	tabelaDestino := tabelaPorTipo(req.TipoDestino)
	if tabelaOrigem == "" || tabelaDestino == "" {
		responder(w, http.StatusBadRequest, models.Response{Erro: `tipo_origem e tipo_destino devem ser "fisica" ou "juridica"`})
		return
	}

	tx, err := h.DB.Begin()
	if err != nil {
		responder(w, http.StatusInternalServerError, models.Response{Erro: err.Error()})
		return
	}
	defer tx.Rollback()

	var saldoOrigem float64
	err = tx.QueryRow(`SELECT saldo FROM `+tabelaOrigem+` WHERE id=$1 FOR UPDATE`, req.OrigemID).Scan(&saldoOrigem)
	if err == sql.ErrNoRows {
		responder(w, http.StatusNotFound, models.Response{Erro: "Conta de origem não encontrada"})
		return
	}
	if err != nil {
		responder(w, http.StatusInternalServerError, models.Response{Erro: err.Error()})
		return
	}
	if saldoOrigem < req.Valor {
		responder(w, http.StatusUnprocessableEntity, models.Response{Erro: "Saldo insuficiente na conta de origem"})
		return
	}

	if _, err = tx.Exec(`UPDATE `+tabelaOrigem+` SET saldo = saldo - $1 WHERE id = $2`, req.Valor, req.OrigemID); err != nil {
		responder(w, http.StatusInternalServerError, models.Response{Erro: err.Error()})
		return
	}

	var existe int
	err = tx.QueryRow(`SELECT id FROM `+tabelaDestino+` WHERE id=$1`, req.DestinoID).Scan(&existe)
	if err == sql.ErrNoRows {
		responder(w, http.StatusNotFound, models.Response{Erro: "Conta de destino não encontrada"})
		return
	}

	if _, err = tx.Exec(`UPDATE `+tabelaDestino+` SET saldo = saldo + $1 WHERE id = $2`, req.Valor, req.DestinoID); err != nil {
		responder(w, http.StatusInternalServerError, models.Response{Erro: err.Error()})
		return
	}

	if err = tx.Commit(); err != nil {
		responder(w, http.StatusInternalServerError, models.Response{Erro: err.Error()})
		return
	}

	responder(w, http.StatusOK, models.Response{
		Mensagem: "Transferência realizada com sucesso",
		Dados: map[string]interface{}{
			"origem_id":  req.OrigemID,
			"destino_id": req.DestinoID,
			"valor":      req.Valor,
		},
	})
}

// DELETE /conta/{id}
func (h *Handler) FecharConta(w http.ResponseWriter, r *http.Request) {
	id, err := extrairID(r, 1)
	if err != nil {
		responder(w, http.StatusBadRequest, models.Response{Erro: "ID inválido"})
		return
	}
	tipo := models.TipoConta(r.URL.Query().Get("tipo"))
	tabela := tabelaPorTipo(tipo)
	if tabela == "" {
		responder(w, http.StatusBadRequest, models.Response{Erro: `query param "tipo" deve ser "fisica" ou "juridica"`})
		return
	}

	res, err := h.DB.Exec(`DELETE FROM `+tabela+` WHERE id=$1`, id)
	if err != nil {
		responder(w, http.StatusInternalServerError, models.Response{Erro: err.Error()})
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		responder(w, http.StatusNotFound, models.Response{Erro: "Conta não encontrada"})
		return
	}

	responder(w, http.StatusOK, models.Response{Mensagem: "Conta encerrada com sucesso"})
}

func tabelaPorTipo(t models.TipoConta) string {
	switch t {
	case models.TipoPessoaFisica:
		return "pessoa_fisica"
	case models.TipoPessoaJuridica:
		return "pessoa_juridica"
	}
	return ""
}
