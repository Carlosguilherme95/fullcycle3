#!/bin/bash

echo "Iniciando o Sistema de Orders - FullCycle 3"
echo "================================================"

# Verificar se o Docker está instalado
if ! command -v docker &> /dev/null; then
    echo "Erro: Docker não está instalado. Por favor, instale o Docker primeiro."
    exit 1
fi

# Verificar se o Docker Compose está instalado
if ! command -v docker-compose &> /dev/null; then
    echo "Erro: Docker Compose não está instalado. Por favor, instale o Docker Compose primeiro."
    exit 1
fi

echo "Docker e Docker Compose encontrados"

# Parar containers existentes
echo "Parando containers existentes..."
docker-compose down

# Construir e iniciar os containers
echo "Construindo e iniciando containers..."
docker-compose up --build -d

# Aguardar um pouco para os serviços iniciarem
echo "Aguardando serviços iniciarem..."
sleep 10

# Verificar status dos containers
echo "Status dos containers:"
docker-compose ps

echo ""
echo "Sistema iniciado com sucesso!"
echo ""
echo "Acesse as aplicações:"
echo "   • Frontend: http://localhost:3000"
echo "   • Backend REST API: http://localhost:8080"
echo "   • GraphQL Playground: http://localhost:8080/graphql"
echo "   • gRPC: localhost:50051"
echo ""
echo "Para parar o sistema, execute: docker-compose down"
echo "Para ver logs, execute: docker-compose logs -f" 