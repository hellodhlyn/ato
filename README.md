# ATO
> ATO is a self-hosted alternative to Google Maps Timeline.

## Usages
### Environment Variables

| Name | Description | Example |
|----------|-------------|---------|
| `ATO_ENV` | The environment | `development` or `production` |
| `DATABASE_URL` | The URL of the database | `postgres://user:password@localhost:5432/db_name` |
| `GOOGLE_MAPS_API_KEY` | The API key for Google Maps | |

### CLI commands

```sh
# Run DB actions
ato db migrate

# Run server
ato server --port 8080
```

## Development
### Generate DB Schema

```sh
# Run DB
docker compose up -d

# Generate DB Schema
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
sqlc generate
```

### Prepare build

```sh
# Build client
cd client
pnpm run build
```
