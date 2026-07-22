# Validade Facil API

API REST do Validade Facil, responsavel por autenticacao, catalogo de produtos, controle de lotes e processamento transacional das movimentacoes de estoque.

O servico foi projetado para instalacoes com infraestrutura propria, mantendo dados operacionais centralizados em PostgreSQL e expondo um contrato HTTP para clientes moveis e outras integracoes autorizadas. O aplicativo oficial esta no repositorio [`validate-facil`](https://github.com/wellissonreis/validate-facil).

## Responsabilidades

- autenticacao de usuarios e gerenciamento de sessoes;
- cadastro, consulta, atualizacao e arquivamento de produtos;
- controle de lotes, datas de validade e imagens;
- registro de entradas, saidas, ajustes e descartes;
- calculo de saldo a partir do historico de movimentacoes;
- baixa automatica por FEFO quando nenhum lote e informado;
- indicadores consolidados para o dashboard operacional;
- consultas de posicao, historico e comparacao de estoque.

## Arquitetura

O projeto adota arquitetura hexagonal para manter as regras de negocio independentes dos detalhes de transporte e persistencia.

```text
cmd/api/                         # inicializacao e composicao da aplicacao
internal/core/domain/            # entidades e contratos do dominio
internal/core/services/          # casos de uso e regras de negocio
internal/core/ports/             # interfaces de entrada e saida
internal/adapters/inbound/http/  # rotas, handlers e middlewares
internal/adapters/outbound/      # persistencia PostgreSQL
internal/database/               # conexao e suporte ao banco
migrations/                      # evolucao versionada do schema
docs/                            # contrato da API
```

Essa organizacao permite testar o dominio isoladamente e substituir componentes de infraestrutura sem transferir responsabilidades para a camada HTTP.

## Integridade do estoque

O saldo nao e armazenado diretamente no produto ou no lote. Ele e derivado da soma das movimentacoes registradas, preservando rastreabilidade e uma fonte unica para auditoria operacional.

As operacoes de saida:

- executam dentro de transacoes;
- bloqueiam o produto durante a alteracao;
- impedem a geracao de saldo negativo;
- priorizam os lotes com menor validade pelo criterio FEFO quando o lote nao e especificado.

## Seguranca

- senhas protegidas com bcrypt;
- tokens de sessao opacos, armazenados no banco somente como hash SHA-256;
- rotas operacionais protegidas por autenticacao Bearer;
- tempo de sessao configuravel;
- CORS com origens permitidas configuraveis;
- upload restrito a JPEG, PNG e WebP, com limite de tamanho configuravel.

Credenciais e configuracoes especificas de cada ambiente nao devem ser versionadas. Para ambientes produtivos, utilize valores exclusivos, TLS, uma politica restritiva de CORS e gerenciamento apropriado de segredos.

## Stack

- Go 1.22 e biblioteca padrao `net/http`;
- PostgreSQL 16;
- pgx v5;
- migrations SQL versionadas;
- Docker Compose para infraestrutura local;
- testes unitarios e de integracao.

## Execucao local

### Pre-requisitos

- Go 1.22 ou superior;
- Docker com Compose para o ambiente PostgreSQL local;
- CLI `migrate` apenas quando as migrations forem executadas fora do Docker.

Crie a configuracao local e inicie a infraestrutura:

```sh
cp .env.example .env
docker compose up -d postgres
docker compose run --rm migrate
go run ./cmd/api
```

Com `make` instalado:

```sh
make db-up
make migrate-up
make run
```

Por padrao, o servico responde em `http://localhost:8080`. Verifique a disponibilidade com:

```sh
curl http://localhost:8080/health
```

## Configuracao

A conexao principal e lida de `config.json`. A variavel `DATABASE_URL` pode ser usada quando a conexao nao estiver definida no arquivo.

As demais opcoes operacionais estao documentadas em `.env.example`:

| Configuracao | Finalidade |
| --- | --- |
| `APP_PORT` | porta HTTP do servico |
| `APP_ENV` | identificacao do ambiente |
| `SESSION_TTL` | duracao das sessoes autenticadas |
| `CORS_ALLOWED_ORIGINS` | origens autorizadas a consumir a API |
| `UPLOAD_DIR` | diretorio de armazenamento das imagens |
| `MAX_UPLOAD_BYTES` | limite por arquivo enviado |
| `POSTGRES_PORT` | porta publicada pelo PostgreSQL local |

## Migrations

Para aplicar migrations com o ambiente Docker:

```sh
docker compose run --rm migrate
```

Para usar uma instancia PostgreSQL externa:

```sh
migrate -path migrations -database "$DATABASE_URL" up
```

Reversoes devem ser executadas de forma deliberada e com backup validado:

```sh
migrate -path migrations -database "$DATABASE_URL" down 1
```

## Autenticacao

Crie o usuario inicial:

```sh
curl -X POST http://localhost:8080/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"uma-senha-segura"}'
```

Envie o token retornado nas rotas protegidas:

```text
Authorization: Bearer <token>
```

O contrato completo de endpoints, parametros e respostas esta em [docs/api.md](docs/api.md).

## Validacao

Execute a suite principal:

```sh
go test ./...
```

Os testes de integracao que utilizam banco exigem um schema migrado e uma URL exclusiva de teste:

```sh
TEST_DATABASE_URL='postgres://usuario:senha@localhost:5432/validade_facil_test?sslmode=disable' make test-integration
```

Nunca aponte a suite de integracao para um banco com dados de producao.

## Operacao em producao

Antes de disponibilizar o servico:

- forneca configuracoes e segredos por um mecanismo apropriado ao ambiente;
- execute migrations como etapa controlada da implantacao;
- limite CORS aos clientes autorizados;
- publique a API somente por HTTPS;
- mantenha backup e monitoramento do PostgreSQL;
- use armazenamento persistente e protegido para os uploads;
- acompanhe falhas HTTP, latencia e disponibilidade do endpoint `/health`.

## Licenca

Consulte o repositorio do produto para informacoes de licenciamento e distribuicao.
