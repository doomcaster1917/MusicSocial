package storage

import (
	"context"
	"errors"
	"musicbands/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("record not found")

// Storage — это структура, которая держит пул соединений с базой.
type Storage struct {
	DB *pgxpool.Pool
}

// New создаёт новое хранилище.
func New(db *pgxpool.Pool) *Storage {
	return &Storage{DB: db}
}

// GetFullArticle достаёт статью по ID.
func (s *Storage) GetFullArticle(ctx context.Context, id int64) (*models.Article, error) {
	// SQL запрос. $1 — это плейсхолдер для аргумента (защита от SQL-инъекций).
	query := `SELECT id, slug, title, seo_description, name, text, img_path FROM articles WHERE id = $1`

	// Объявляем переменную для результата.
	var article models.Article

	// QueryRow выполняет запрос и возвращает одну строку.
	// Scan раскладывает колонки из базы в поля нашей структуры.
	err := s.DB.QueryRow(ctx, query, id).Scan(
		&article.ID,
		&article.Slug,
		&article.Title,
		&article.SeoDescription,
		&article.Name,
		&article.Text,
		&article.ImgPath,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) { // pgx говорит, что строк нет
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &article, nil
}

func (s *Storage) CreateArticle(ctx context.Context, article *models.Article) error {

}