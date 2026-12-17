# ---- build stage: compile a static binary ----
FROM golang:1.27.5-alpine3.25 AS build

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o go-data ./cmd/server && mkdir -p /out/data

# ---- runtime stage: just the binary + assets, no Go toolchain ----
FROM gcr.io/distroless/static-debian13

WORKDIR /app
COPY --from=build /app/go-data ./go-data
COPY --from=build /app/web ./web
COPY --from=build /app/config.json ./config.json
COPY --from=build /out/data ./data

EXPOSE 9000

CMD ["./go-data"]
