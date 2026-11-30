package main

import (
	"github.com/go-chi/chi/v5"
)

func (app *application) routes() *chi.Mux {
	// Инициализируем новый маршрутизатор chi.
	router := chi.NewRouter()

	// Регистрируем шаблоны URL и методы обработчиков.
	router.Get("/v1/articles/{id}", app.getArticleHandler)

	// Возвращаем экземпляр chi.Mux
	return router
}
