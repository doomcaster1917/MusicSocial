CREATE TYPE speaker_type AS ENUM ('user', 'band', 'venue');
-- speaker_type задаёт допустимые типы спикеров и не позволяет записать опечатку.

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    birth_date DATE,
    last_activity DATE DEFAULT NULL,
    favourite_bands TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[],
    location TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[]
);
-- users хранит пользователей. UUID генерируется автоматически, если INSERT не передал id.
-- DATE подходит для nullable pgtype.Date, а TEXT[] хранит списки любимых групп и локаций.

CREATE TABLE bands (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    made_date DATE,
    last_activity DATE DEFAULT NULL,
    location TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[]
);
-- bands хранит музыкальные группы. Поле id нужно для внешних связей и диалогов.
-- made_date и last_activity могут быть NULL, а location содержит список мест.

CREATE TABLE venues (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    made_date DATE,
    last_activity DATE DEFAULT NULL,
    location TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[]
);
-- venues хранит площадки. Их UUID используется в подписках, аватарах и диалогах.
-- made_date и last_activity могут быть NULL, а location содержит список мест.

CREATE TABLE avatars (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    img_path TEXT NOT NULL,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    band_id UUID REFERENCES bands(id) ON DELETE CASCADE,
    venue_id UUID REFERENCES venues(id) ON DELETE CASCADE,
    CHECK (num_nonnulls(user_id, band_id, venue_id) = 1)
);
-- avatars хранит изображение и ссылку ровно на одного владельца.
-- Внешние ключи проверяют владельца и удаляют его аватары вместе с ним.
-- CHECK требует заполнить ровно одно из полей user_id, band_id или venue_id.

CREATE TABLE private_dialogues (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    speaker_one_id UUID NOT NULL,
    speaker_two_id UUID NOT NULL,
    speaker_one_type speaker_type NOT NULL,
    speaker_two_type speaker_type NOT NULL,
    CHECK (speaker_one_type <> speaker_two_type OR speaker_one_id <> speaker_two_id)
);
-- private_dialogues хранит двух спикеров по UUID и их типы.
-- CHECK не допускает диалог сущности с самой собой.
-- Полиморфные UUID нельзя напрямую связать одним внешним ключом с тремя таблицами.

CREATE TABLE user_friends (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE NO ACTION,
    friend_id UUID NOT NULL REFERENCES users(id) ON DELETE NO ACTION,
    PRIMARY KEY (user_id, friend_id),
    CHECK (user_id < friend_id)
);
-- user_friends хранит взаимную дружбу одной строкой на пару пользователей.
-- Составной PRIMARY KEY запрещает повтор пары, а CHECK не допускает обратный дубль.
-- NO ACTION не удаляет связь автоматически при удалении пользователя.

CREATE TABLE user_followed_bands (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    band_id UUID NOT NULL REFERENCES bands(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, band_id)
);
-- user_followed_bands связывает пользователя с группой, на которую он подписан.
-- CASCADE удаляет связь, если удалён пользователь или группа.

CREATE TABLE user_followed_venues (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    venue_id UUID NOT NULL REFERENCES venues(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, venue_id)
);
-- user_followed_venues связывает пользователя с площадкой, на которую он подписан.
-- Составной PRIMARY KEY не допускает повторной подписки на ту же площадку.

CREATE TABLE band_followed_bands (
    band_id UUID NOT NULL REFERENCES bands(id) ON DELETE CASCADE,
    followed_band_id UUID NOT NULL REFERENCES bands(id) ON DELETE CASCADE,
    PRIMARY KEY (band_id, followed_band_id),
    CHECK (band_id <> followed_band_id)
);
-- band_followed_bands хранит подписки групп друг на друга.
-- CHECK запрещает группе подписываться на саму себя.

CREATE TABLE band_followed_venues (
    band_id UUID NOT NULL REFERENCES bands(id) ON DELETE CASCADE,
    venue_id UUID NOT NULL REFERENCES venues(id) ON DELETE CASCADE,
    PRIMARY KEY (band_id, venue_id)
);
-- band_followed_venues хранит площадки, на которые подписана группа.

CREATE TABLE venue_followed_bands (
    venue_id UUID NOT NULL REFERENCES venues(id) ON DELETE CASCADE,
    band_id UUID NOT NULL REFERENCES bands(id) ON DELETE CASCADE,
    PRIMARY KEY (venue_id, band_id)
);
-- venue_followed_bands хранит группы, на которые подписана площадка.

CREATE TABLE venue_followed_venues (
    venue_id UUID NOT NULL REFERENCES venues(id) ON DELETE CASCADE,
    followed_venue_id UUID NOT NULL REFERENCES venues(id) ON DELETE CASCADE,
    PRIMARY KEY (venue_id, followed_venue_id),
    CHECK (venue_id <> followed_venue_id)
);
-- venue_followed_venues хранит подписки площадок друг на друга.
-- CHECK запрещает площадке подписываться на саму себя.
