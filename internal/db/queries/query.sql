-- name: InsertPoint :exec
insert into points (uid, latitude, longitude, altitude, source, raw) values ($1, $2, $3, $4, $5, $6);

-- name: GetPointsFiltered :many
select * from points p
where p.created_at >= @since and p.created_at <= @until
order by p.created_at asc;

-- name: GetUserCredential :one
select * from web_authn_credentials limit 1;

-- name: InsertUserCredential :exec
insert into web_authn_credentials (web_authn_id, credential_id, public_key, attestation_type, raw_data) values ($1, $2, $3, $4, $5);

-- name: UpdateUserCredentialRawData :exec
update web_authn_credentials set raw_data = $2, updated_at = now() where web_authn_id = $1;
