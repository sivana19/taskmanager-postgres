package main

import (
	"log"
	"net/http"

	deliveryhttp "github.com/sivana19/taskmanager-postgres/internal/delivery/http"
	"github.com/sivana19/taskmanager-postgres/internal/infrastructure/auth"
	"github.com/sivana19/taskmanager-postgres/internal/infrastructure/config"
	"github.com/sivana19/taskmanager-postgres/internal/repository/postgres"
	"github.com/sivana19/taskmanager-postgres/internal/usecase"
	"github.com/sivana19/taskmanager-postgres/migrations"
	"github.com/sivana19/taskmanager-postgres/pkg/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := database.NewConnection(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	if err := database.RunMigrations(db, migrations.FS); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	jwtManager := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTTTL)

	taskRepo := postgres.NewTaskRepository(db)
	userRepo := postgres.NewUserRepository(db)

	taskUC := usecase.NewTaskUsecase(taskRepo)
	userUC := usecase.NewUserUsecase(userRepo, jwtManager)

	taskHandler := deliveryhttp.NewTaskHandler(taskUC)
	userHandler := deliveryhttp.NewUserHandler(userUC)

	router := deliveryhttp.NewRouter(taskHandler, userHandler, jwtManager)

	log.Printf("listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		log.Fatal(err)
	}
}
