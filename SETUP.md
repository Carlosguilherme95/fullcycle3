# Setup e Uso do Sistema de Orders - FullCycle 3

## Início Rápido

### Pré-requisitos
- Docker Desktop
- Docker Compose
- Git

### Execução
1. Clone o repositório
2. Execute um dos comandos abaixo:

**Linux/Mac:**
```bash
chmod +x run.sh
./run.sh
```

**Windows:**
```cmd
run.bat
```

**Manual:**
```bash
docker-compose up --build -d
```

## Estrutura do Projeto

```
fullcycle3/
├── backend/                    # Backend em Go
│   ├── cmd/main.go            # Ponto de entrada da aplicação
│   ├── internal/              # Código interno da aplicação
│   │   ├── models/            # Modelos de dados
│   │   ├── repository/        # Camada de acesso a dados
│   │   ├── service/           # Lógica de negócio
│   │   └── handlers/          # Handlers HTTP/gRPC/GraphQL
│   ├── migrations/            # Migrações do banco de dados
│   ├── proto/                 # Definições protobuf
│   └── Dockerfile
├── frontend/                  # Frontend em React/TypeScript
│   ├── src/
│   │   ├── components/        # Componentes React
│   │   ├── services/          # Serviços de API
│   │   └── types/             # Tipos TypeScript
│   └── Dockerfile
├── docker-compose.yaml        # Configuração dos containers
├── api.http                   # Requests de teste
└── README.md                  # Documentação principal
```

## 🔧 Tecnologias Utilizadas

### Backend
- **Go 1.21**: Linguagem principal
- **Gin**: Framework web para REST API
- **gRPC**: Comunicação RPC
- **GraphQL**: Query language
- **PostgreSQL**: Banco de dados
- **Docker**: Containerização

### Frontend
- **React 18**: Framework frontend
- **TypeScript**: Tipagem estática
- **Tailwind CSS**: Framework CSS
- **Axios**: Cliente HTTP
- **Docker**: Containerização

## 📡 APIs Disponíveis

### 1. REST API (Porta 8080)

#### Listar Orders
```bash
GET http://localhost:8080/order
```

**Response:**
```json
{
  "orders": [
    {
      "id": "uuid",
      "customer_name": "João Silva",
      "product_name": "Notebook Dell",
      "quantity": 2,
      "total_price": 3500.00,
      "status": "pending",
      "created_at": "2024-01-01T10:00:00Z",
      "updated_at": "2024-01-01T10:00:00Z"
    }
  ],
  "count": 1
}
```

#### Criar Order
```bash
POST http://localhost:8080/order
Content-Type: application/json

{
  "customer_name": "João Silva",
  "product_name": "Notebook Dell",
  "quantity": 2,
  "total_price": 3500.00,
  "status": "pending"
}
```

### 2. GraphQL (Porta 8080)

#### Playground
Acesse: http://localhost:8080/graphql

#### Query - Listar Orders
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

#### Mutation - Criar Order
```graphql
mutation {
  createOrder(input: {
    customer_name: "João Silva"
    product_name: "Notebook Dell"
    quantity: 2
    total_price: 3500.00
    status: "pending"
  }) {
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

### 3. gRPC (Porta 50051)

#### ListOrders
```protobuf
service OrderService {
  rpc ListOrders(ListOrdersRequest) returns (ListOrdersResponse);
  rpc CreateOrder(CreateOrderRequest) returns (CreateOrderResponse);
}
```

## 🗄️ Banco de Dados

### Tabela: orders
```sql
CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_name VARCHAR(255) NOT NULL,
    product_name VARCHAR(255) NOT NULL,
    quantity INTEGER NOT NULL,
    total_price DECIMAL(10,2) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### Status Possíveis
- `pending`: Pendente
- `processing`: Processando
- `completed`: Concluído
- `cancelled`: Cancelado

## 🧪 Testando as APIs

### Usando o arquivo api.http
1. Instale a extensão REST Client no VS Code
2. Abra o arquivo `api.http`
3. Clique em "Send Request" para cada request

### Usando curl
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

### Usando GraphQL Playground
1. Acesse http://localhost:8080/graphql
2. Use as queries e mutations mostradas acima

## 🔍 Troubleshooting

### Problemas Comuns

#### 1. Porta já em uso
```bash
# Verificar processos usando as portas
lsof -i :8080
lsof -i :3000
lsof -i :50051

# Matar processo se necessário
kill -9 <PID>
```

#### 2. Containers não iniciam
```bash
# Verificar logs
docker-compose logs

# Reconstruir containers
docker-compose down
docker-compose up --build
```

#### 3. Banco de dados não conecta
```bash
# Verificar se o PostgreSQL está rodando
docker-compose ps postgres

# Verificar logs do PostgreSQL
docker-compose logs postgres
```

#### 4. Frontend não carrega
```bash
# Verificar se o frontend está construindo
docker-compose logs frontend

# Reconstruir frontend
docker-compose build frontend
```

### Comandos Úteis

```bash
# Ver status dos containers
docker-compose ps

# Ver logs em tempo real
docker-compose logs -f

# Parar todos os containers
docker-compose down

# Limpar volumes (cuidado: apaga dados)
docker-compose down -v

# Reconstruir sem cache
docker-compose build --no-cache

# Executar comando em container específico
docker-compose exec backend sh
docker-compose exec postgres psql -U postgres -d orders_db
```

## 📊 Monitoramento

### Health Check
```bash
curl http://localhost:8080/health
```

### Métricas do Sistema
- **CPU**: `docker stats`
- **Memória**: `docker stats`
- **Logs**: `docker-compose logs -f`

## 🔒 Segurança

### Variáveis de Ambiente
- Configure senhas fortes para produção
- Use secrets do Docker para dados sensíveis
- Habilite SSL/TLS para produção

### Boas Práticas
- Sempre use HTTPS em produção
- Implemente autenticação/autorização
- Valide inputs em todas as APIs
- Use prepared statements para SQL

## 🚀 Deploy em Produção

### Docker Compose para Produção
```yaml
version: '3.8'
services:
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_PASSWORD_FILE: /run/secrets/db_password
    secrets:
      - db_password
    volumes:
      - postgres_data:/var/lib/postgresql/data
    networks:
      - app_network

  backend:
    build: ./backend
    environment:
      - GIN_MODE=release
    secrets:
      - db_password
    networks:
      - app_network

  frontend:
    build: ./frontend
    networks:
      - app_network

secrets:
  db_password:
    file: ./secrets/db_password.txt

volumes:
  postgres_data:

networks:
  app_network:
    driver: bridge
```

### Nginx Reverse Proxy
```nginx
server {
    listen 80;
    server_name your-domain.com;

    location / {
        proxy_pass http://frontend:3000;
    }

    location /api/ {
        proxy_pass http://backend:8080/;
    }

    location /graphql {
        proxy_pass http://backend:8080/graphql;
    }
}
```

## 📝 Contribuindo

1. Fork o projeto
2. Crie uma branch para sua feature
3. Commit suas mudanças
4. Push para a branch
5. Abra um Pull Request

## 📄 Licença

Este projeto é parte do curso FullCycle 3. 