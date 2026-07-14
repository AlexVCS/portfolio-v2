FROM golang:1.26.5-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/portfolio-v2 .

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/portfolio-v2 /portfolio-v2

ENV PORT=10000
EXPOSE 10000

ENTRYPOINT ["/portfolio-v2"]
