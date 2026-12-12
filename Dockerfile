FROM golang:1.27.5-alpine AS build

WORKDIR /src
ENV CGO_ENABLED=0

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /bin/alerts . \
    && mkdir /data

FROM scratch

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build --chown=65532:65532 /data /data
COPY --from=build --chown=65532:65532 --chmod=0700 /data /tmp
COPY --from=build /bin/alerts /alerts

USER 65532:65532
ENV DATA_DIRECTORY=/data \
    TMPDIR=/tmp
VOLUME ["/data"]
EXPOSE 8080
ENTRYPOINT ["/alerts"]
