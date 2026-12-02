# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS compilacion
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /baul ./cmd/baul

FROM gcr.io/distroless/static-debian12:nonroot
ENV GOMEMLIMIT=64MiB
COPY --from=compilacion /baul /baul
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/baul"]
# "arrancar" aplica las migraciones pendientes y luego inicia el servidor.
CMD ["arrancar"]
