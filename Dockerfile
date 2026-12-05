FROM golang:1.22 AS build
ARG VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags "-X main.version=${VERSION}" -o /out/coordinator ./cmd/coordinator && \
    CGO_ENABLED=0 go build -ldflags "-X main.version=${VERSION}" -o /out/shard ./cmd/shard

FROM gcr.io/distroless/static
COPY --from=build /out/ /usr/local/bin/
