<div align="center">

# Contrato HTTP — Validade Fácil API

Referência de integração do aplicativo Validade Fácil com a API REST.

`http://localhost:8080` • JSON • Bearer Token

</div>

## Convenções

- Corpos e respostas utilizam `application/json`, exceto upload de imagem.
- Datas de domínio utilizam o formato `AAAA-MM-DD`.
- Identificadores são UUIDs.
- Rotas protegidas exigem `Authorization: Bearer <token>`.
- A URL base pode variar conforme o ambiente.

## Autenticação

### Criar usuário

```http
POST /auth/register
Content-Type: application/json

{
  "username": "admin",
  "password": "uma-senha-segura"
}
```

### Iniciar sessão

```http
POST /auth/login
Content-Type: application/json

{
  "username": "admin",
  "password": "uma-senha-segura"
}
```

Use o token retornado nas chamadas protegidas:

```http
Authorization: Bearer <token>
```

## Endpoints

### Rotas públicas

| Método | Rota | Finalidade |
| --- | --- | --- |
| `GET` | `/health` | Verifica a disponibilidade da API |
| `POST` | `/auth/register` | Cria um usuário |
| `POST` | `/auth/login` | Inicia uma sessão |
| `GET` | `/uploads/{arquivo}` | Obtém uma imagem armazenada |

### Rotas autenticadas

| Método | Rota | Finalidade |
| --- | --- | --- |
| `GET` | `/auth/me` | Retorna o usuário da sessão |
| `POST` | `/auth/logout` | Encerra a sessão atual |
| `GET` | `/products?query=&barcode=` | Lista ou busca produtos |
| `GET` | `/products/summary` | Retorna indicadores do dashboard |
| `POST` | `/products` | Cadastra produto e estoque inicial |
| `GET` | `/products/{id}` | Consulta um produto |
| `PATCH` | `/products/{id}` | Atualiza um produto |
| `DELETE` | `/products/{id}` | Arquiva um produto |
| `POST` | `/products/{id}/stock-entries` | Registra entrada |
| `POST` | `/products/{id}/stock-outputs` | Registra saída |
| `POST` | `/products/{id}/discard-expired` | Descarta o saldo vencido |
| `POST` | `/products/{id}/image` | Envia imagem no campo multipart `image` |
| `PATCH` | `/lots/{id}` | Atualiza a validade de um lote |
| `GET` | `/stock/positions` | Consulta a posição consolidada |
| `GET` | `/stock/movements` | Consulta o histórico |
| `GET` | `/stock/comparison` | Compara entradas, saídas e divergência |

## Produtos

### Cadastrar produto

```http
POST /products
Authorization: Bearer <token>
Content-Type: application/json

{
  "codigoBarras": "789000000001",
  "nome": "Arroz",
  "quantidade": 10,
  "validade": "2027-01-31",
  "lote": "LOTE-A"
}
```

Exemplo de resposta:

```json
{
  "id": "uuid",
  "codigoBarras": "789000000001",
  "nome": "Arroz",
  "quantidade": 10,
  "validade": "2027-01-31",
  "lote": "LOTE-A",
  "lotes": [
    {
      "id": "uuid",
      "codigo": "LOTE-A",
      "quantidade": 10,
      "validade": "2027-01-31",
      "criadoEm": "2026-06-23T12:00:00Z",
      "atualizadoEm": "2026-06-23T12:00:00Z"
    }
  ],
  "criadoEm": "2026-06-23T12:00:00Z",
  "atualizadoEm": "2026-06-23T12:00:00Z"
}
```

### Registrar entrada

```http
POST /products/{id}/stock-entries
Authorization: Bearer <token>
Content-Type: application/json

{
  "quantidade": 5,
  "validade": "2026-12-31",
  "lote": "LOTE-B",
  "motivo": "Compra"
}
```

### Registrar saída automática por FEFO

Quando `lotId` não é informado, a API prioriza o lote com vencimento mais próximo.

```http
POST /products/{id}/stock-outputs
Authorization: Bearer <token>
Content-Type: application/json

{
  "quantidade": 2,
  "motivo": "Venda"
}
```

### Registrar saída de um lote específico

```json
{
  "quantidade": 2,
  "lotId": "uuid",
  "motivo": "Venda"
}
```

## Consultas de estoque

As rotas `/stock/movements` e `/stock/comparison` aceitam:

| Filtro | Finalidade |
| --- | --- |
| `productId` | Restringe a um produto |
| `lotId` | Restringe a um lote |
| `startDate` | Data inicial no formato `AAAA-MM-DD` |
| `endDate` | Data final no formato `AAAA-MM-DD` |

Exemplo:

```http
GET /stock/movements?productId=uuid&startDate=2026-07-01&endDate=2026-07-31
Authorization: Bearer <token>
```

## Upload de imagem

```bash
curl -X POST http://localhost:8080/products/{id}/image \
  -H "Authorization: Bearer <token>" \
  -F "image=@produto.webp"
```

Formatos aceitos: JPEG, PNG e WebP. O limite é definido por `MAX_UPLOAD_BYTES`.

## Erros

Formato padrão:

```json
{
  "error": {
    "code": "validation_error",
    "message": "dados inválidos"
  }
}
```

| Código | HTTP | Significado |
| --- | ---: | --- |
| `validation_error` | 400 | Dados de entrada inválidos |
| `unauthorized` | 401 | Sessão ausente ou inválida |
| `not_found` | 404 | Recurso não encontrado |
| `conflict` | 409 | Conflito com o estado atual |
| `insufficient_stock` | 409 | Saldo insuficiente |

## Configuração da URL no aplicativo

| Ambiente | `EXPO_PUBLIC_API_URL` |
| --- | --- |
| Expo Web / iOS Simulator | `http://localhost:8080` |
| Android Emulator | `http://10.0.2.2:8080` |
| Aparelho físico | `http://<IP-da-maquina>:8080` |

O dispositivo precisa alcançar a máquina que executa a API. Em produção, publique o serviço por HTTPS.
