@echo off
echo Iniciando o Sistema de Orders - FullCycle 3
echo ================================================

REM Verificar se o Docker está instalado
docker --version >nul 2>&1
if %errorlevel% neq 0 (
    echo Erro: Docker não está instalado. Por favor, instale o Docker primeiro.
    pause
    exit /b 1
)

REM Verificar se o Docker Compose está instalado
docker-compose --version >nul 2>&1
if %errorlevel% neq 0 (
    echo Erro: Docker Compose não está instalado. Por favor, instale o Docker Compose primeiro.
    pause
    exit /b 1
)

echo Docker e Docker Compose encontrados

REM Parar containers existentes
echo Parando containers existentes...
docker-compose down

REM Construir e iniciar os containers
echo Construindo e iniciando containers...
docker-compose up --build -d

REM Aguardar um pouco para os serviços iniciarem
echo Aguardando serviços iniciarem...
timeout /t 10 /nobreak >nul

REM Verificar status dos containers
echo Status dos containers:
docker-compose ps

echo.
echo Sistema iniciado com sucesso!
echo.
echo Acesse as aplicações:
echo    • Frontend: http://localhost:3000
echo    • Backend REST API: http://localhost:8080
echo    • GraphQL Playground: http://localhost:8080/graphql
echo    • gRPC: localhost:50051
echo.
echo Para parar o sistema, execute: docker-compose down
echo Para ver logs, execute: docker-compose logs -f
pause 