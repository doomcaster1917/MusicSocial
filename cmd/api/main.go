package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"musicbands/internal/storage"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const version = "1.0.0"

type config struct {
	port int
	env  string
	db   struct { // <--- добавляем
		dsn string // Data Source Name — строка подключения
	}
}

// Определим структуру приложения, которая будет содержать зависимости для
// обработчиков HTTP, вспомогательных функций и middleware. На данный момент
// она содержит копию структуры конфигурации и логгер. По мере развития проекта
// она будет включать в себя гораздо больше.
type application struct {
	config  config
	logger  *log.Logger
	storage *storage.Storage // <--- Добавили
}

func main() {
	// Объявляем экземпляр структуры config.
	var cfg config

	// Записываем значения флагов командной строки port и env в структуру
	// конфигурации. По умолчанию мы используем номер порта 8000 и среду development.
	flag.IntVar(&cfg.port, "port", 8000, "API server port")
	flag.StringVar(&cfg.env, "env", "development", "Environment (development|staging|production)")
	flag.StringVar(&cfg.db.dsn, "db-dsn", "postgres://postgres:postgres@localhost:5432/musicsocial?sslmode=disable", "PostgreSQL DSN")
	flag.Parse()

	// Инициализируем новый логгер, который записывает сообщения в стандартный вывод
	// с указанием текущей даты и времени.
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	dbURL := cfg.db.dsn

	// Создаём пул соединений.
	dbPool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		logger.Fatal("Unable to connect to database:", err)
	}
	defer dbPool.Close() // Важно: закрываем пул при выходе.

	// Создаём хранилище.
	store := storage.New(dbPool)

	// Теперь передаём store в приложение.
	app := &application{
		config:  cfg,
		logger:  logger,
		storage: store, // <--- Передали
	}

	// Объявляем новый мультиплексор и добавляем маршрут `/v1/healthcheck`,
	// который будет перенаправлять запросы в метод `healhcheckHandler`
	// (мы создадим его чуть позже).
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/healthcheck", app.healthcheckHandler)

	// Объявляем HTTP-сервер с настройками тайм-аута, который прослушивает порт,
	// указанный в структуре конфигурации, и использует созданный выше мультиплексор.
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.port),
		Handler:      app.routes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	// Запускаем HTTP-сервер
	logger.Printf("starting %s server on %s", cfg.env, srv.Addr)
	err = srv.ListenAndServe()
	logger.Fatal(err)
}
