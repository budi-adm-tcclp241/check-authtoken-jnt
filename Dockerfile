FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod *.go index.html ./
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /app .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /app /app
ENTRYPOINT ["/app"]
