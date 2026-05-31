### Client Builder
FROM --platform=$BUILDPLATFORM node:22-slim AS client-builder

WORKDIR /usr/src/app

COPY client/package.json .
COPY client/pnpm-lock.yaml .
COPY client/pnpm-workspace.yaml .

RUN npm install -g pnpm
RUN pnpm install

COPY client/ .

RUN pnpm run build


### Server Builder
FROM --platform=$BUILDPLATFORM golang:1.26.3-alpine AS server-builder
ARG TARGETOS
ARG TARGETARCH
RUN apk update && apk add git && apk add ca-certificates && apk add tzdata

WORKDIR /usr/src/app
COPY go.mod .
COPY go.sum .
RUN go mod download

COPY . .
COPY --from=client-builder /usr/src/app/build/* internal/servers/client/
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -a -ldflags '-s' -o dist/ato ./cmd/ato


### Make executable image
FROM scratch

COPY --from=server-builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=server-builder /etc/passwd /etc/passwd
COPY --from=server-builder /usr/src/app/dist /

CMD [ "/ato", "--help" ]
