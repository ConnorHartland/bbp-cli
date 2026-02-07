# Build stage
FROM golang:1.25-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
ARG COMMIT=none
ARG DATE=unknown

RUN CGO_ENABLED=0 go build -ldflags "-s -w \
    -X github.com/connorhartland/bbp/cmd.version=${VERSION} \
    -X github.com/connorhartland/bbp/cmd.commit=${COMMIT} \
    -X github.com/connorhartland/bbp/cmd.date=${DATE}" \
    -o /usr/local/bin/bbp .

# Runtime stage
FROM alpine:3.21

RUN apk add --no-cache ca-certificates && \
    adduser -D -h /home/bbp bbp

COPY --from=build /usr/local/bin/bbp /usr/local/bin/bbp

USER bbp

ENTRYPOINT ["/usr/local/bin/bbp"]
