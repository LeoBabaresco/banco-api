package models

type TipoConta string

const (
	TipoPessoaFisica   TipoConta = "fisica"
	TipoPessoaJuridica TipoConta = "juridica"
)

type PessoaFisica struct {
	ID           int     `json:"id"`
	RendaMensal  float64 `json:"renda_mensal"`
	Idade        int     `json:"idade"`
	NomeCompleto string  `json:"nome_completo"`
	Celular      string  `json:"celular"`
	Email        string  `json:"email"`
	Categoria    string  `json:"categoria"`
	Saldo        float64 `json:"saldo"`
}

type PessoaJuridica struct {
	ID               int     `json:"id"`
	Faturamento      float64 `json:"faturamento"`
	Idade            int     `json:"idade"`
	NomeFantasia     string  `json:"nome_fantasia"`
	Celular          string  `json:"celular"`
	EmailCorporativo string  `json:"email_corporativo"`
	Categoria        string  `json:"categoria"`
	Saldo            float64 `json:"saldo"`
}

type CriarContaRequest struct {
	Tipo             TipoConta `json:"tipo"`
	RendaMensal      float64   `json:"renda_mensal,omitempty"`
	NomeCompleto     string    `json:"nome_completo,omitempty"`
	Email            string    `json:"email,omitempty"`
	Faturamento      float64   `json:"faturamento,omitempty"`
	NomeFantasia     string    `json:"nome_fantasia,omitempty"`
	EmailCorporativo string    `json:"email_corporativo,omitempty"`
	Idade            int       `json:"idade"`
	Celular          string    `json:"celular"`
	Categoria        string    `json:"categoria"`
}

type DepositoRequest struct {
	Valor float64   `json:"valor"`
	Tipo  TipoConta `json:"tipo"`
}

type SaqueRequest struct {
	Valor float64   `json:"valor"`
	Tipo  TipoConta `json:"tipo"`
}

type TransferenciaRequest struct {
	OrigemID    int       `json:"origem_id"`
	DestinoID   int       `json:"destino_id"`
	TipoOrigem  TipoConta `json:"tipo_origem"`
	TipoDestino TipoConta `json:"tipo_destino"`
	Valor       float64   `json:"valor"`
}

type Response struct {
	Mensagem string      `json:"mensagem,omitempty"`
	Erro     string      `json:"erro,omitempty"`
	Dados    interface{} `json:"dados,omitempty"`
}
