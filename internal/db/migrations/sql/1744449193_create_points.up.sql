create table points (
  id bigserial primary key,
  uid varchar(40) not null,
  latitude float not null,
  longitude float not null,
  altitude float not null,
  source varchar(255) not null,
  raw jsonb not null,
  created_at timestamp with time zone not null default now(),
  updated_at timestamp with time zone not null default now(),
  unique (uid)
);
