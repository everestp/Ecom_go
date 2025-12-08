-- name: ListProducts :many
SELECT
  *
FROM
  product;

-- name: FindProductByID :one
SELECT
  *
FROM
  product
WHERE
  id = $1;