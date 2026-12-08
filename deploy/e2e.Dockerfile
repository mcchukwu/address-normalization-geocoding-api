# The end-to-end test image. It carries the tools scripts/e2e.sh needs so a
# developer only needs Go and Docker to verify the project.
FROM golang:1.27-bookworm

RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      postgresql-client \
      osm2pgsql \
      curl \
      ca-certificates \
 && rm -rf /var/lib/apt/lists/*

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN chmod +x scripts/*.sh

ENTRYPOINT ["scripts/e2e.sh"]
