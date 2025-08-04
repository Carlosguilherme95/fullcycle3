package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"fullcycle3/backend/internal/handlers"
	"fullcycle3/backend/internal/repository"
	"fullcycle3/backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/graphql-go/handler"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	// Carregar variáveis de ambiente
	if err := godotenv.Load(); err != nil {
		log.Println("Arquivo .env não encontrado, usando variáveis de ambiente do sistema")
	}

	// Configurações do banco de dados
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbName := getEnv("DB_NAME", "orders_db")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")

	// Conectar ao banco de dados
	db, err := connectDB(dbHost, dbPort, dbName, dbUser, dbPassword)
	if err != nil {
		log.Fatal("Erro ao conectar ao banco de dados:", err)
	}
	defer db.Close()

	// Inicializar repositório, service e handlers
	orderRepo := repository.NewOrderRepository(db)
	orderService := service.NewOrderService(orderRepo)

	restHandler := handlers.NewRestHandler(orderService)
	grpcHandler := handlers.NewGrpcHandler(orderService)

	graphqlHandler, err := handlers.NewGraphQLHandler(orderService)
	if err != nil {
		log.Fatal("Erro ao criar handler GraphQL:", err)
	}

	// Configurar rotas REST
	router := gin.Default()

	// Middleware CORS
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Rotas REST
	router.GET("/health", restHandler.HealthCheck)
	router.GET("/order", restHandler.ListOrders)
	router.POST("/order", restHandler.CreateOrder)

	// Configurar GraphQL
	schema := graphqlHandler.GetSchema()
	graphqlHandlerInstance := handler.New(&handler.Config{
		Schema:   &schema,
		Pretty:   true,
		GraphiQL: true,
	})

	router.Any("/graphql", gin.WrapH(graphqlHandlerInstance))

	// Iniciar servidor HTTP
	httpPort := getEnv("HTTP_PORT", "8080")
	log.Printf("Servidor HTTP iniciando na porta %s", httpPort)
	if err := router.Run(":" + httpPort); err != nil {
		log.Fatal("Erro ao iniciar servidor HTTP:", err)
	}

	// Servidor gRPC desabilitado - requer geração de protobuf
	log.Println("Servidor gRPC desabilitado - requer geração de protobuf")
	_ = grpcHandler // Evitar warning de variável não usada
}

// connectDB conecta ao banco de dados PostgreSQL
func connectDB(host, port, dbName, user, password string) (*sql.DB, error) {
	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbName)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}

	log.Println("Conectado ao banco de dados PostgreSQL")
	return db, nil
}

// getEnv obtém uma variável de ambiente ou retorna um valor padrão
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
