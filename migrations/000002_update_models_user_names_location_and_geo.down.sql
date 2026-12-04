-- Возвращаем location к массиву, сохраняя значения в лексикографическом порядке ключей.
ALTER TABLE users
    ADD COLUMN location_array TEXT[];

UPDATE users AS u
SET location_array = ARRAY(
    SELECT value
    FROM jsonb_each_text(u.location) AS item(key, value)
    ORDER BY key
);

ALTER TABLE users
    DROP COLUMN location;

ALTER TABLE users
    RENAME COLUMN location_array TO location;

ALTER TABLE users
    ALTER COLUMN location SET DEFAULT ARRAY[]::TEXT[],
    ALTER COLUMN location SET NOT NULL;

-- В старой схеме было одно поле name, поэтому собираем новое значение из доступных частей.
ALTER TABLE users
    ADD COLUMN name TEXT;

UPDATE users
SET name = COALESCE(
    NULLIF(nickname, ''),
    NULLIF(concat_ws(' ', NULLIF(first_name, ''), NULLIF(last_name, '')), ''),
    ''
);

ALTER TABLE users
    ALTER COLUMN name SET NOT NULL,
    DROP COLUMN first_name,
    DROP COLUMN last_name,
    DROP COLUMN nickname;

-- Эти поля отсутствовали в предыдущей модели.
ALTER TABLE bands
    DROP COLUMN address,
    DROP COLUMN show_on_map;

ALTER TABLE venues
    DROP COLUMN address,
    DROP COLUMN show_on_map;
