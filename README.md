# ATO
> ATO is a self-hosted alternative to Google Maps Timeline.

## Usages
### Environment Variables

| Name | Description | Example |
|----------|-------------|---------|
| `DATABASE_URL` | The URL of the database | `postgres://user:password@localhost:5432/db_name` |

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
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
sqlc generate
```
