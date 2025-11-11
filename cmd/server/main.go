package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"github.com/username/user-rewards-api/internal/handler"
	"github.com/username/user-rewards-api/internal/middleware"
	"github.com/username/user-rewards-api/internal/repository"
	"github.com/username/user-rewards-api/internal/service"
)

func main() {
	// Подключаемся к БД с retry-логикой.
	dsn := "postgres://postgres:postgres@postgres:5432/user_rewards?sslmode=disable"

	var db *sqlx.DB
	var err error
	maxRetries := 10
	retryDelay := 2 * time.Second

	log.Println("Connecting to database...")
	for i := 0; i < maxRetries; i++ {
		db, err = sqlx.Open("postgres", dsn)
		if err != nil {
			log.Printf("Attempt %d/%d: Failed to open database connection: %v", i+1, maxRetries, err)
			time.Sleep(retryDelay)
			continue
		}

		err = db.Ping()
		if err == nil {
			log.Println("✅ Database connected successfully")
			break
		}

		log.Printf("Attempt %d/%d: Failed to ping database: %v", i+1, maxRetries, err)
		db.Close()
		time.Sleep(retryDelay)
	}

	if err != nil {
		log.Fatalf("Failed to connect to database after %d attempts: %v", maxRetries, err)
	}
	defer db.Close()

	// Инициализируем слой репозиториев.
	userRepo := repository.NewUserRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	userTaskRepo := repository.NewUserTaskRepository(db)

	// Инициализируем слой бизнес-логики.
	userService := service.NewUserService(userRepo, taskRepo, userTaskRepo)

	// Инициализируем JWT Manager с временем жизни токена 24 часа.
	jwtManager := middleware.NewJWTManager("your-secret-key-change-this", 24*time.Hour)

	// Инициализируем HTTP handlers.
	authHandler := handler.NewAuthHandler(userService, jwtManager)
	userHandler := handler.NewUserHandler(userService)

	// Настраиваем маршрутизатор.
	r := chi.NewRouter()

	// Подключаем глобальные middleware.
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)

	// Публичные маршруты (без аутентификации).
	r.Post("/auth/register", authHandler.Register)

	// Приватные маршруты (требуют JWT токен).
	r.Route("/users", func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(jwtManager))

		r.Get("/leaderboard", userHandler.GetLeaderboard)
		r.Get("/{id}/status", userHandler.GetUserStatus)
		r.Post("/{id}/task/complete", userHandler.CompleteTask)
		r.Post("/{id}/referrer", userHandler.ApplyReferral)
	})

	// Запускаем HTTP сервер.
	port := ":8080"
	log.Printf("🚀 Server starting on %s\n", port)
	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
