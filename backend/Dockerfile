FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copiar arquivo de dependências
COPY go.mod ./

# Baixar dependências do módulo
RUN go mod download

# Copiar código fonte
COPY . .

# Gerar go.sum e compilar aplicação
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/main.go

# Imagem final
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copiar binário compilado
COPY --from=builder /app/main .

# Expor portas HTTP e gRPC
EXPOSE 8080 50051

# Comando de execução
CMD ["./main"] 