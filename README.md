<div align="center">

# Validade Fácil API

### API transacional para controle de produtos, lotes, validades e estoque

Back-end do Validade Fácil, desenvolvido em Go e PostgreSQL com arquitetura hexagonal, autenticação por sessão e rastreabilidade das movimentações.

[![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Architecture](https://img.shields.io/badge/Arquitetura-Hexagonal-6C63FF)](#arquitetura)
[![API](https://img.shields.io/badge/API-REST-009688)](docs/api.md)

[Responsabilidades](#responsabilidades) • [Arquitetura](#arquitetura) • [Executar](#execução-local) • [Contrato HTTP](docs/api.md)

</div>

## Sobre o projeto

A **Validade Fácil API** centraliza autenticação, catálogo e operações de estoque para o aplicativo [Validade Fácil](https://github.com/wellissonreis/validate-facil). Foi projetada para instalações com infraestrutura própria, mantendo os dados operacionais em PostgreSQL e expondo um contrato HTTP para clientes autorizados.

O domínio prioriza consistência e auditoria: o saldo é calculado a partir do histórico de movimentações, saídas impedem estoque negativo e, quando nenhum lote é informado, a baixa segue o critério **FEFO** — primeiro o lote com vencimento mais próximo.

## Responsabilidades

| Domínio | Capacidades |
| --- | --- |
| **Autenticação** | Cadastro, login, consulta da sessão e logout |
| **Produtos** | Cadastro, consulta, atualização, arquivamento e imagens |
| **Lotes** | Identificação, validade, quantidade e atualização |
| **Movimentações** | Entradas, saídas, ajustes e descartes |
| **Estoque** | Saldo derivado do histórico, posição consolidada e comparação |
| **Dashboard** | Indicadores agregados para acompanhamento operacional |

## Arquitetura

A aplicação usa arquitetura hexagonal para preservar as regras de negócio dos detalhes de HTTP e PostgreSQL.

```mermaid
flowchart LR
    HTTP["HTTP / handlers"] --> Ports["Portas de entrada"]
    Ports --> Core["Domínio e serviços"]
    Core --> Out["Portas de saída"]
    Out --> PG["PostgreSQL"]
```

```text
cmd/api/                         # inicialização e composição
internal/core/domain/            # entidades e contratos do domínio
internal/core/services/          # casos de uso e regras de negócio
internal/core/ports/             # interfaces de entrada e saída
internal/adapters/inbound/http/  # rotas, handlers e middlewares
internal/adapters/outbound/      # persistência PostgreSQL
internal/database/               # conexão e suporte ao banco
migrations/                      # evolução versionada do schema
docs/                            # contrato da API
```

Essa estrutura favorece testes isolados do domínio e permite substituir componentes de infraestrutura sem levar regras de negócio para a camada HTTP.

## Consistência do estoque

O saldo não é armazenado diretamente no produto ou lote; ele é derivado da soma das movimentações. Essa decisão mantém uma fonte única de auditoria e permite reconstruir a posição do estoque.

As saídas:

- são executadas dentro de transações;
- bloqueiam o produto durante a alteração;
- rejeitam operações que gerariam saldo negativo;
- aplicam FEFO quando o lote não é especificado.

## Segurança

- senhas protegidas com bcrypt;
- tokens opacos, armazenados apenas como hash SHA-256;
- rotas operacionais protegidas por Bearer Token;
- duração de sessão configurável;
- CORS com lista configurável de origens;
- uploads limitados a JPEG, PNG e WebP, com tamanho máximo configurável.

Em produção, utilize TLS, segredos exclusivos, política restritiva de CORS e armazenamento persistente protegido.

## Stack

- Go 1.22 e `net/http`
- PostgreSQL 16
- pgx v5
- migrations SQL versionadas
- Docker Compose
- testes unitários e de integração

## Execução local

### Pré-requisitos

- Go 1.22 ou superior
- Docker com Compose
- CLI `migrate` somente para migrations fora do Docker

### 1. Clone e configure

```bash
git clone https://github.com/wellissonreis/validade-facil-api.git
cd validade-facil-api
cp .env.example .env
```

### 2. Inicie o banco e aplique as migrations

```bash
docker compose up -d postgres
docker compose run --rm migrate
```

### 3. Execute a API

```bash
go run ./cmd/api
```

Com `make` instalado:

```bash
make db-up
make migrate-up
make run
```

A API responde por padrão em `http://localhost:8080`. Verifique:

```bash
curl http://localhost:8080/health
```

## Configuração

A conexão principal é lida de `config.json`. A variável `DATABASE_URL` é usada quando a conexão não estiver definida no arquivo.

| Variável | Finalidade |
| --- | --- |
| `APP_PORT` | Porta HTTP do serviço |
| `APP_ENV` | Identificação do ambiente |
| `SESSION_TTL` | Duração das sessões |
| `CORS_ALLOWED_ORIGINS` | Origens autorizadas |
| `UPLOAD_DIR` | Diretório das imagens |
| `MAX_UPLOAD_BYTES` | Limite de cada upload |
| `POSTGRES_PORT` | Porta publicada pelo PostgreSQL local |

Consulte [.env.example](.env.example) para os valores disponíveis.

## Autenticação

Crie o usuário inicial:

```bash
curl -X POST http://localhost:8080/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"uma-senha-segura"}'
```

Envie o token retornado nas rotas protegidas:

```http
Authorization: Bearer <token>
```

Veja endpoints, filtros, payloads e erros em **[Contrato da API](docs/api.md)**.

## Migrations

Ambiente Docker:

```bash
docker compose run --rm migrate
```

PostgreSQL externo:

```bash
migrate -path migrations -database "$DATABASE_URL" up
```

Reversões devem ser deliberadas e precedidas por backup validado:

```bash
migrate -path migrations -database "$DATABASE_URL" down 1
```

## Validação

```bash
go test ./...
```

Testes de integração exigem um schema migrado e uma base exclusiva:

```bash
TEST_DATABASE_URL='postgres://usuario:senha@localhost:5432/validade_facil_test?sslmode=disable' make test-integration
```

> Nunca execute a suíte de integração contra um banco com dados de produção.

## Checklist de produção

- fornecer configurações e segredos pelo mecanismo do ambiente;
- executar migrations como etapa controlada da implantação;
- limitar CORS aos clientes autorizados;
- publicar a API apenas por HTTPS;
- manter backup e monitoramento do PostgreSQL;
- persistir e proteger o diretório de uploads;
- acompanhar falhas HTTP, latência e o endpoint `/health`.

## Repositórios do produto

- **Mobile:** [wellissonreis/validate-facil](https://github.com/wellissonreis/validate-facil)
- **API:** [wellissonreis/validade-facil-api](https://github.com/wellissonreis/validade-facil-api)
