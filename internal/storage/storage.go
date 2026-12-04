package storage

import (
	"context"
	"errors"
	"musicbands/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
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

// GetUser загружает пользователя и поля, которые хранятся непосредственно в users.
func (s *Storage) GetUser(ctx context.Context, id pgtype.UUID) (*models.Users, error) {
	query := `
		SELECT id, first_name, last_name, nickname, birth_date,
		       last_activity, favourite_bands, location
		FROM users
		WHERE id = $1
	`

	var user models.Users
	err := s.DB.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.FirstName,
		&user.LastName,
		&user.Nickname,
		&user.BirthDate,
		&user.LastActivity,
		&user.FavouriteBands,
		&user.Location,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &user, nil
}

// GetBand загружает из базы одну группу по её UUID.
func (s *Storage) GetBand(ctx context.Context, id pgtype.UUID) (*models.Bands, error) {
	query := `
		SELECT id, name, made_date, last_activity, location, address, show_on_map
		FROM bands
		WHERE id = $1
	`

	var band models.Bands
	err := s.DB.QueryRow(ctx, query, id).Scan(
		&band.ID,
		&band.Name,
		&band.MadeDate,
		&band.LastActivity,
		&band.Location,
		&band.Address,
		&band.ShowOnMap,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &band, nil
}

// GetVenue загружает из базы одну площадку по её UUID.
func (s *Storage) GetVenue(ctx context.Context, id pgtype.UUID) (*models.Venues, error) {
	query := `
		SELECT id, name, made_date, last_activity, location, address, show_on_map
		FROM venues
		WHERE id = $1
	`

	var venue models.Venues
	err := s.DB.QueryRow(ctx, query, id).Scan(
		&venue.ID,
		&venue.Name,
		&venue.MadeDate,
		&venue.LastActivity,
		&venue.Location,
		&venue.Address,
		&venue.ShowOnMap,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &venue, nil
}
