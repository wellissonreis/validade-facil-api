# Contrato da API

Base local: `http://localhost:8080`. Corpos e respostas usam JSON, exceto upload de imagem.

## Rotas públicas

| Método | Rota | Corpo |
|---|---|---|
| `GET` | `/health` | — |
| `POST` | `/auth/register` | `{"username":"admin","password":"password123"}` |
| `POST` | `/auth/login` | `{"username":"admin","password":"password123"}` |
| `GET` | `/uploads/{arquivo}` | — |

## Rotas autenticadas

Todas requerem `Authorization: Bearer <token>`.

| Método | Rota | Finalidade |
|---|---|---|
| `GET` | `/auth/me` | Usuário da sessão |
| `POST` | `/auth/logout` | Encerra a sessão atual |
| `GET` | `/products?query=&barcode=` | Lista ou busca produtos |
| `GET` | `/products/summary` | Contadores de produtos e estoque para dashboard |
| `POST` | `/products` | Cadastra produto e estoque inicial |
| `GET` | `/products/{id}` | Consulta produto |
| `PATCH` | `/products/{id}` | Atualiza produto |
| `DELETE` | `/products/{id}` | Arquiva produto |
| `POST` | `/products/{id}/stock-entries` | Registra entrada |
| `POST` | `/products/{id}/stock-outputs` | Registra saída |
| `POST` | `/products/{id}/discard-expired` | Descarta saldo vencido |
| `POST` | `/products/{id}/image` | Envia imagem multipart no campo `image` |
| `PATCH` | `/lots/{id}` | Altera validade do lote |
| `GET` | `/stock/positions` | Posição consolidada |
| `GET` | `/stock/movements` | Histórico de movimentações |
| `GET` | `/stock/comparison` | Entradas, saídas e divergência |

Filtros de `/stock/movements` e `/stock/comparison`: `productId`, `lotId`, `startDate` e `endDate`. Datas usam `AAAA-MM-DD`.

## Produto

Cadastro:

```json
{
  "codigoBarras": "789000000001",
  "nome": "Arroz",
  "quantidade": 10,
  "validade": "2027-01-31",
  "lote": "LOTE-A"
}
```

Resposta:

```json
{
  "id": "uuid",
  "codigoBarras": "789000000001",
  "nome": "Arroz",
  "quantidade": 10,
  "validade": "2027-01-31",
  "lote": "LOTE-A",
  "lotes": [{
    "id": "uuid",
    "codigo": "LOTE-A",
    "quantidade": 10,
    "validade": "2027-01-31",
    "criadoEm": "2026-06-23T12:00:00Z",
    "atualizadoEm": "2026-06-23T12:00:00Z"
  }],
  "criadoEm": "2026-06-23T12:00:00Z",
  "atualizadoEm": "2026-06-23T12:00:00Z"
}
```

Entrada:

```json
{"quantidade":5,"validade":"2026-12-31","lote":"LOTE-B","motivo":"Compra"}
```

Saída automática FEFO:

```json
{"quantidade":2,"motivo":"Venda"}
```

Saída de lote específico:

```json
{"quantidade":2,"lotId":"uuid","motivo":"Venda"}
```

## Erros

```json
{"error":{"code":"validation_error","message":"dados inválidos"}}
```

Códigos relevantes: `validation_error` (400), `unauthorized` (401), `not_found` (404), `conflict` (409) e `insufficient_stock` (409).

## URL no Expo

Configure `EXPO_PUBLIC_API_URL` no frontend:

- Expo Web/iOS Simulator: `http://localhost:8080`
- Android Emulator: `http://10.0.2.2:8080`
- Aparelho físico: `http://<IP-da-máquina>:8080`
