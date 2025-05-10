create table api_credentials (
  id bigserial primary key,
  api_token_hash bytea not null,
  scopes varchar(255)[] not null,
  created_at timestamp with time zone not null default now(),
  updated_at timestamp with time zone not null default now(),
  unique (api_token_hash)
);
