# FullCycle 3 - Sistema de Orders

Este projeto implementa um sistema completo de gerenciamento de orders com múltiplas interfaces de API.

## Tecnologias Utilizadas

- **Backend**: Go (Gin, gRPC, GraphQL)
- **Frontend**: React + TypeScript
- **Banco de Dados**: PostgreSQL
- **Containerização**: Docker + Docker Compose

## Pré-requisitos

- Docker
- Docker Compose

## Como Executar

### 1. Clone o repositório
```bash
git clone <seu-repositorio>
cd fullcycle3
```

### 2. Execute o projeto
```bash
docker compose up -d
```

### 3. Acesse as aplicações

- **Frontend**: http://localhost:3000
- **Backend REST API**: http://localhost:8080
- **GraphQL Playground**: http://localhost:8080/graphql
- **gRPC**: localhost:50051

## Endpoints Disponíveis

### REST API (Porta 8080)
- `GET /order` - Listar todas as orders
- `POST /order` - Criar nova order

### GraphQL (Porta 8080)
- Query `listOrders` - Listar todas as orders
- Mutation `createOrder` - Criar nova order

### gRPC (Porta 50051)
- `ListOrders` - Listar todas as orders
- `CreateOrder` - Criar nova order

## Estrutura do Banco de Dados

### Tabela: orders
- `id` (UUID, Primary Key)
- `customer_name` (VARCHAR)
- `product_name` (VARCHAR)
- `quantity` (INTEGER)
- `total_price` (DECIMAL)
- `status` (VARCHAR)
- `created_at` (TIMESTAMP)
- `updated_at` (TIMESTAMP)

## Estrutura do Projeto

```
fullcycle3/
├── backend/
│   ├── cmd/
│   ├── internal/
│   ├── pkg/
│   ├── migrations/
│   └── Dockerfile
├── frontend/
│   ├── src/
│   ├── public/
│   └── Dockerfile
├── docker-compose.yaml
├── api.http
└── README.md
```

## Testando as APIs

Use o arquivo `api.http` para testar as APIs ou execute os comandos abaixo:

### REST API
```bash
# Listar orders
curl -X GET http://localhost:8080/order

# Criar order
curl -X POST http://localhost:8080/order \
  -H "Content-Type: application/json" \
  -d '{
    "customer_name": "João Silva",
    "product_name": "Notebook Dell",
    "quantity": 2,
    "total_price": 3500.00,
    "status": "pending"
  }'
```

### GraphQL
```graphql
query {
  listOrders {
    id
    customer_name
    product_name
    quantity
    total_price
    status
    created_at
  }
}
```

## 🔧 Desenvolvimento

Para desenvolvimento local:

1. **Backend**:
   ```bash
   cd backend
   go mod tidy
   go run cmd/main.go
   ```

2. **Frontend**:
   ```bash
   cd frontend
   npm install
   npm start
   ```

## 📊 Status dos Serviços

- ✅ REST API (Porta 8080)
- ✅ GraphQL (Porta 8080)
- ✅ gRPC (Porta 50051)
- ✅ Frontend (Porta 3000)
- ✅ PostgreSQL (Porta 5432) 