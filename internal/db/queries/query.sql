-- name: InsertPoint :exec
insert into points (uid, latitude, longitude, altitude, source, raw) values ($1, $2, $3, $4, $5, $6);

-- name: GetPointsFiltered :many
select * from points p
where p.created_at >= @since and p.created_at <= @until
order by p.created_at asc;
