-- name: CreateURL :execresult
INSERT INTO urls (url, short_code, created_at, updated_at)
VALUES (?, ?, ?, ?);

-- name: GetURLByID :one
SELECT id, url, short_code, created_at, updated_at, access_count
FROM urls
WHERE id = ? LIMIT 1;

-- name: GetURLByCode :one
SELECT id, url, short_code, created_at, updated_at, access_count
FROM urls
WHERE short_code = ? LIMIT 1;

-- name: IncrementAccessCount :execrows
UPDATE urls
SET access_count = access_count + 1, updated_at = updated_at
WHERE short_code = ?;

-- name: UpdateURL :execrows
UPDATE urls
SET url = ?, updated_at = ?
WHERE short_code = ?;

-- name: DeleteURL :execrows
DELETE FROM urls
WHERE short_code = ?;
