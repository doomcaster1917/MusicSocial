-- Разбиваем прежнее поле name на поля, которые теперь есть в модели Users.
ALTER TABLE users
    ADD COLUMN first_name TEXT,
    ADD COLUMN last_name TEXT,
    ADD COLUMN nickname TEXT;

-- Старое значение сохраняем в first_name, а новых данных для остальных полей пока нет.
UPDATE users
SET first_name = name,
    last_name = '',
    nickname = '';

ALTER TABLE users
    ALTER COLUMN first_name SET NOT NULL,
    ALTER COLUMN last_name SET NOT NULL,
    ALTER COLUMN nickname SET NOT NULL,
    DROP COLUMN name;

-- Для Go map[string]string используем JSONB, где ключи и значения являются строками.
ALTER TABLE users
    ADD COLUMN location_json JSONB;

-- Старый массив переносим в объект с ключами "1", "2" и так далее.
UPDATE users AS u
SET location_json = COALESCE(
    (
        SELECT jsonb_object_agg(position::TEXT, place)
        FROM unnest(u.location) WITH ORDINALITY AS item(place, position)
    ),
    '{}'::JSONB
);

ALTER TABLE users
    DROP COLUMN location;

ALTER TABLE users
    RENAME COLUMN location_json TO location;

ALTER TABLE users
    ALTER COLUMN location SET DEFAULT '{}'::JSONB,
    ALTER COLUMN location SET NOT NULL;

-- Адрес и флаг отображения добавляются в модели Bands и Venues.
ALTER TABLE bands
    ADD COLUMN address TEXT NOT NULL DEFAULT '',
    ADD COLUMN show_on_map BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE venues
    ADD COLUMN address TEXT NOT NULL DEFAULT '',
    ADD COLUMN show_on_map BOOLEAN NOT NULL DEFAULT FALSE;
