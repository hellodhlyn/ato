-- name: InsertPoint :exec
insert into points (uid, latitude, longitude, altitude, source, raw) values ($1, $2, $3, $4, $5, $6);
