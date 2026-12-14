# Baut ask me als statisches Go-Binary ohne Abhängigkeiten.
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /askme ./cmd/askme

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /askme /askme
ENV PORT=8080
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/askme"]
