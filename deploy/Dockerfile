FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /out/localization ./cmd/server
FROM gcr.io/distroless/static-debian12
COPY --from=build /out/localization /localization
ENTRYPOINT ["/localization"]
