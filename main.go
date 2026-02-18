package main

import (
	"fmt"
	"go-apirest-boilerplate/internal/config"
	"go-apirest-boilerplate/internal/db"
	handlers2 "go-apirest-boilerplate/internal/handlers"
	"go-apirest-boilerplate/internal/middleware"
	"go-apirest-boilerplate/internal/repositories"
	"go-apirest-boilerplate/internal/services"
	"net/http"
	"os"
)

func main() {
	config.LoadEnv()

	// Conecta ao banco de dados usando a nova configuração
	database, err := config.ConnectDB()
	if err != nil {
		fmt.Printf("Erro ao conectar ao banco de dados: %v\n", err)
		// Em produção, talvez você queira continuar ou sair dependendo da criticidade
	} else {
		fmt.Println("Conexão com o banco de dados estabelecida com sucesso!")
		defer database.Close()
	}

	// Exemplo de como inicializar o sqlc queries
	queries := db.New(database)
	_ = queries // Pode ser usado em handlers

	// Exemplo de uso do sqlc (comentado pois a tabela pode não existir ou estar vazia)
	/*
		users, err := queries.ListUsers(context.Background())
		if err == nil {
			fmt.Printf("Usuários encontrados: %d\n", len(users))
		}
	*/

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Fallback caso não esteja no .env
	}

	// Configura repositories
	userRepo := repositories.NewUserRepository(queries, database)

	// Configura services
	userService := services.NewUserService(userRepo)

	// Configura handlers
	authHandler := &handlers2.AuthHandler{
		Queries: queries,
		DB:      database,
	}

	userHandler := &handlers2.UserHandler{
		UserService: userService,
	}

	// Configura middleware
	authMiddleware := middleware.AuthMiddleware(queries)

	http.HandleFunc("POST /api/authenticate", authHandler.Authenticate)
	http.HandleFunc("POST /api/user/create", authMiddleware(middleware.AdminOnly(userHandler.CreateUser)))

	http.HandleFunc("GET /api-info", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Servidor CloudAgenda rodando na porta %s\n", port)
		if database != nil {
			fmt.Fprintf(w, "Status do Banco: Conectado")
		} else {
			fmt.Fprintf(w, "Status do Banco: Desconectado")
		}
	})

	fmt.Printf("Servidor iniciando na porta %s...\n", port)
	err = http.ListenAndServe(":"+port, nil)
	if err != nil {
		fmt.Printf("Erro ao iniciar o servidor: %v\n", err)
		os.Exit(1)
	}
}
