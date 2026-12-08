FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
ARG COMMIT=
ARG BUILT=
ARG PKG=github.com/mcchukwu/address-normalization-geocoding-api/internal/buildinfo
RUN CGO_ENABLED=0 go build -trimpath \
      -ldflags="-s -w -X ${PKG}.Version=${VERSION} -X ${PKG}.Commit=${COMMIT} -X ${PKG}.Built=${BUILT}" \
      -o /out/geocoded ./cmd/geocoded

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/geocoded /geocoded
EXPOSE 8080 9090
USER nonroot
ENTRYPOINT ["/geocoded"]
