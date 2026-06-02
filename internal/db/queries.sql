-- name: GetURL :one
SELECT url FROM urls WHERE token = ? LIMIT 1;

-- name: CreateURL :exec
INSERT INTO urls (token, url, title) VALUES (?, ?, ?);

-- name: TokenExists :one
SELECT EXISTS(SELECT 1 FROM urls WHERE token = ?) AS found;

-- name: AddTimestamp :exec
INSERT INTO timestamps (token) VALUES (?);

-- name: GetAnalytics :one
SELECT
  url,
  title,
  (SELECT COUNT(*) FROM timestamps WHERE token=urls.token AND ts > datetime('now', '-24 hours')) AS clicks_24_h,
  (SELECT COUNT(*) FROM timestamps WHERE token=urls.token AND ts > datetime('now', '-7 days')) AS clicks_7_d
FROM urls WHERE urls.token = ?;
