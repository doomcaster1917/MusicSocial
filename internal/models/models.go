package models

import (
	"github.com/jackc/pgx/v5/pgtype"
)

// Article описывает статью о музыке.
// Теги `json` нужны, чтобы потом отдавать это в API в правильном формате.
type Users struct {
	ID             pgtype.UUID         `json:"id"`
	FirstName      string              `json:"first_name"`
	LastName       string              `json:"last_name"`
	Nickname       string              `json:"nickname"`
	BirthDate      pgtype.Date         `json:"birth_date"`
	Avatars        []*Avatars          `json:"avatars"`
	LastActivity   pgtype.Date         `json:"last_activity"`
	FavouriteBands []string            `json:"favourite_bands"`
	FollowedBands  []*Bands            `json:"followed_bands"`
	FollowedVenues []*Venues           `json:"followed_venues"`
	Dialogues      []*PrivateDialogues `json:"dialogues"`
	Friends        []*Users            `json:"friends"`
	Location       map[string]string   `json:"location"`
}

type Venues struct {
	ID            pgtype.UUID         `json:"id"`
	Name          string              `json:"name"`
	MadeDate      pgtype.Date         `json:"made_date"`
	Avatars       []*Avatars          `json:"avatars"`
	LastActivity  pgtype.Date         `json:"last_activity"`
	Venues        []*Venues           `json:"followed_venues"`
	FollowedBands []*Bands            `json:"followed_bands"`
	Followers     []*Users            `json:"friends"`
	Dialogues     []*PrivateDialogues `json:"dialogues"`
	Location      []string            `json:"location"`
	Address       string              `json:"address"`
	ShowOnMap     bool                `json:"show_on_map"`
}

type Bands struct {
	ID             pgtype.UUID         `json:"id"`
	Name           string              `json:"name"`
	MadeDate       pgtype.Date         `json:"made_date"`
	Avatars        []*Avatars          `json:"avatars"`
	LastActivity   pgtype.Date         `json:"activity"`
	FollowedVenues []*Venues           `json:"followed_venues"`
	FollowedBands  []*Bands            `json:"followed"`
	Followers      []*Users            `json:"friends"`
	Dialogues      []*PrivateDialogues `json:"dialogue"`
	Location       []string            `json:"location"`
	Address        string              `json:"address"`
	ShowOnMap      bool                `json:"show_on_map"`
}

type Avatars struct {
	ID      pgtype.UUID `json:"id"`
	ImgPath string      `json:"img_path"`
}

type PrivateDialogues struct {
	ID             pgtype.UUID `json:"id"`
	SpeakerOneId   pgtype.UUID `json:"speaker_one_id"`
	SpeakerTwoId   pgtype.UUID `json:"speaker_two_id"`
	SpeakerOneType string      `json:"speaker_one_type"`
	SpeakerTwoType string      `json:"speaker_two_type"`
}
