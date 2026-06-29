# 🏦 Banco API

API REST de operações bancárias desenvolvida em **Go** com banco de dados **PostgreSQL**.

## 🚀 Tecnologias
- Go 1.22
- PostgreSQL 16
- Docker
- Proteção CSRF

## 📋 Funcionalidades
- Criar conta (pessoa física ou jurídica)
- Consultar saldo
- Depositar dinheiro
- Sacar dinheiro
- Transferir entre contas
- Fechar conta

## 🗄️ Estrutura do Projeto

banco-api/

├── cmd/main.go

├── internal/

│   ├── db/db.go

│   ├── handlers/conta.go

│   ├── middleware/csrf.go

│   └── models/models.go

└── migrations/

├── 001_create_tables.up.sql

└── 001_create_tables.down.sql

## ⚙️ Como rodar

### Pré-requisitos
- Go 1.22+
- Docker

### 1. Subir o banco
```bash
docker run -d --name banco-postgres -e POSTGRES_USER=postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=banco_db -p 5432:5432 postgres:16
```

### 2. Rodar o servidor
```bash
go run ./cmd/main.go
```

## 🔒 Proteção CSRF

Todas as operações de escrita exigem um token CSRF no header `X-CSRF-Token`.

Obter token:

GET /csrf-token

## 📡 Rotas

| Método | Rota | Descrição |
|--------|------|-----------|
| POST | `/conta` | Criar conta |
| GET | `/conta/{id}/saldo` | Consultar saldo |
| POST | `/conta/{id}/deposito` | Depositar |
| POST | `/conta/{id}/saque` | Sacar |
| POST | `/conta/transferencia` | Transferir |
| DELETE | `/conta/{id}` | Fechar conta |