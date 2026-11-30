package main

import (
	"errors"
	"fmt"
	"musicbands/internal/storage"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (app *application) getArticleHandler(w http.ResponseWriter, r *http.Request) {
	param := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(param, 10, 64)
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}
	// Вызываем метод хранилища.
	// Context берём из запроса (r.Context()), чтобы если клиент отменит запрос, запрос к БД тоже отменился.
	article, err := app.storage.GetFullArticle(r.Context(), id)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		app.logger.Println("DB error:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Отдаём результат. Пока просто текстом, но скоро перейдём на JSON.
	fmt.Fprintf(w, "Name: %s\nText: %s\nImg: %s\n", article.Name, article.Text, article.ImgPath)
}
