### Client Builder
FROM node:22-slim AS client-builder

WORKDIR /usr/src/app

COPY client/package.json .
COPY client/pnpm-lock.yaml .

RUN npm install -g pnpm
RUN pnpm install

COPY client/ .

RUN pnpm run build


### Server Builder
FROM golang:1.24-alpine AS server-builder
RUN apk update && apk add git && apk add ca-certificates && apk add tzdata

WORKDIR /usr/src/app
COPY go.mod .
COPY go.sum .
RUN go mod download

COPY . .
COPY --from=client-builder /usr/src/app/build/* internal/servers/client/
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -ldflags '-s' -o dist/ato ./cmd/ato


### Make executable image
FROM scratch

COPY --from=server-builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=server-builder /etc/passwd /etc/passwd
COPY --from=server-builder /usr/src/app/dist /

CMD [ "/ato", "--help" ]
