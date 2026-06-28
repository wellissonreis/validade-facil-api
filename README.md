# Validade Fácil Backend

API REST em Go para autenticação, catálogo de produtos, lotes, validades e controle transacional de estoque do Validade Fácil.

## Stack

- Go 1.22 e `net/http`
- PostgreSQL 16
- Docker Compose e migrations SQL
- Arquitetura hexagonal
- Sessões opacas com tokens armazenados como SHA-256 e senhas com bcrypt

## Execução local

```sh
cp .env.example .env
docker compose up -d postgres
docker compose run --rm migrate
go run ./cmd/api
```

Ou, com `make` instalado:

```sh
make db-up
make run
```

A API inicia em `http://localhost:8080`. A conexao da API fica em `config.json`; por padrao usa banco `CPlus5`, usuario `CPlus5` e senha `masterkey`. Para trocar, edite:

```json
{
  "database": {
    "host": "localhost",
    "port": 5432,
    "name": "CPlus5",
    "user": "CPlus5",
    "password": "masterkey",
    "sslMode": "disable"
  }
}
```

Se a porta 5432 estiver ocupada no Docker, altere `POSTGRES_PORT` no `.env` e a porta em `config.json`.

## Migrations

Para aplicar todas as migrations pendentes em um banco local fora do Docker, instale o CLI `migrate` e rode pela pasta `BackEnd/src`.

Se o comando `migrate` nao existir no Windows, instale antes por uma destas opcoes:

```bat
scoop install migrate
```

Ou, se tiver Go instalado:

```bat
go install -tags "postgres" github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

Se instalou com `go install` e o Windows ainda nao reconhecer `migrate`, adicione esta pasta ao `PATH`:

```text
%USERPROFILE%\go\bin
```

Depois confirme que o comando ficou disponivel:

```bat
migrate -version
```

No Windows `cmd`:

```bat
migrate -path migrations -database "postgres://CPlus5:masterkey@localhost:5432/CPlus5?sslmode=disable" up
```

Exemplo usando o banco `bds`:

```bat
migrate -path migrations -database "postgres://bds:masterkey@localhost:5432/bds?sslmode=disable" up
```

No PowerShell:

```powershell
migrate -path migrations -database "postgres://CPlus5:masterkey@localhost:5432/CPlus5?sslmode=disable" up
```

Para desfazer apenas a ultima migration:

```bat
migrate -path migrations -database "postgres://CPlus5:masterkey@localhost:5432/CPlus5?sslmode=disable" down 1
```

Esse comando tambem aplica a migration `000003_auth_schema`, que cria o schema `validade` e move as tabelas de autenticacao para `validade.users` e `validade.sessions`.

Se estiver usando o PostgreSQL do Docker Compose, use:

```sh
docker compose run --rm migrate
```

## Autenticação

Crie o primeiro usuário:

```sh
curl -X POST http://localhost:8080/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"password123"}'
```

Use o token retornado nas rotas protegidas:

```text
Authorization: Bearer <token>
```

## Recursos

- Autenticação: registro, login, sessão atual e logout.
- Produtos: listagem, busca, consulta, cadastro, edição e arquivamento.
- Estoque: entrada, saída específica por lote ou saída automática FEFO.
- Lotes: atualização de validade e descarte de itens vencidos.
- Consultas: posição, movimentações e comparação de estoque.
- Imagens: upload JPEG, PNG ou WebP limitado por `MAX_UPLOAD_BYTES`.
- CORS configurável por `CORS_ALLOWED_ORIGINS`.

O contrato completo está em [docs/api.md](docs/api.md).

## Testes

```sh
go test ./...
```

O teste ponta a ponta requer um banco migrado:

```sh
TEST_DATABASE_URL='postgres://CPlus5:masterkey@localhost:5432/CPlus5?sslmode=disable' make test-integration
```

## Modelo de estoque

O saldo não é armazenado no produto ou no lote. Ele é calculado pela soma imutável de `stock_movements`. Toda saída bloqueia o produto dentro de uma transação e impede saldo negativo. Sem um lote explícito, a saída consome primeiro os lotes com menor validade (FEFO).
