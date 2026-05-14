package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"orgstruct/internal/handlers"
	"orgstruct/internal/repository"
	"orgstruct/internal/service"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// Инициализируем основной логгер приложения
	// Используем NewTextHandler для удобного чтения в консоли разработки
	loggerInstance := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	// Устанавливаем его как стандартный
	slog.SetDefault(loggerInstance)

	// Контекст с сигналом завершения
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Подключение к PostgreSQL через GORM
	dbURL := getEnv("DB_URL", "postgres://postgres:pass@postgres:5432/orgstruct?sslmode=disable")

	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // GORM логирует SQL отдельно
	})
	if err != nil {
		loggerInstance.Error("не удалось подключиться к PostgreSQL", "err", err)
		os.Exit(1)
	}

	// Проверяем соединение
	sqlDB, err := db.DB()
	if err != nil {
		loggerInstance.Error("не удалось получить sql.DB", "err", err)
		os.Exit(1)
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		loggerInstance.Error("БД не пингуется", "err", err)
		os.Exit(1)
	}

	loggerInstance.Info("PostgreSQL подключён")

	defer func() {
		if err := sqlDB.Close(); err != nil {
			loggerInstance.Error("ошибка закрытия соединения с БД", "err", err)
		}
	}()

	// пробрасываем loggerInstance во все слои
	deptRepo := repository.NewDepartmentRepository(db)
	emplRepo := repository.NewEmployeeRepository(db)

	// Передаем логгер в сервисы
	deptSvc := service.NewDeptService(deptRepo, loggerInstance)
	emplSvc := service.NewEmplService(emplRepo, loggerInstance)

	// Передаем логгер в хендлеры
	deptHandler := handlers.NewDeptHandler(deptSvc, loggerInstance)
	emplHandler := handlers.NewEmplHandler(emplSvc, loggerInstance)

	mux := http.NewServeMux()
	deptHandler.RegisterRoutes(mux)
	emplHandler.RegisterRoutes(mux)

	addr := getEnv("HTTP_ADDR", ":8080")

	server := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	loggerInstance.Info("сервер запускается", "addr", addr)

	// Запускаем сервер в горутине
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			loggerInstance.Error("ошибка запуска сервера", "err", err)
			os.Exit(1)
		}
	}()

	// Ожидание сигнала завершения
	<-ctx.Done()
	loggerInstance.Info("получен сигнал завершения")

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		loggerInstance.Error("ошибка при остановке сервера", "err", err)
		os.Exit(1)
	}

	loggerInstance.Info("сервер остановлен")
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
