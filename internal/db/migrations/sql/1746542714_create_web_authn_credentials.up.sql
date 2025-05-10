create table web_authn_credentials (
  id bigserial primary key,
  web_authn_id bytea not null,
  credential_id bytea not null,
  public_key bytea not null,
  attestation_type varchar(255) not null,
  raw_data jsonb not null,
  created_at timestamp with time zone not null default now(),
  updated_at timestamp with time zone not null default now(),
  unique (web_authn_id)
);
