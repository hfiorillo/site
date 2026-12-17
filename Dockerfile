ARG NODE_VERSION=22
ARG GO_VERSION=1.27.5

FROM node:${NODE_VERSION}-alpine AS css
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY view/ ./view/
COPY content/ ./content/
RUN npx @tailwindcss/cli -i view/css/app.css -o /styles.css --minify

FROM golang:${GO_VERSION}-alpine AS build

ENV CGO_ENABLED=0

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
COPY --from=css /styles.css ./public/styles.css

RUN go install github.com/a-h/templ/cmd/templ@v0.3.1020
RUN templ generate

RUN CGO_ENABLED=0 go build \
    -ldflags "-s -w" \
    -o /app ./main.go

FROM gcr.io/distroless/static-debian13:nonroot@sha256:25ac8f0c3b2334a9eb05452266bd4697864a8c8ef0ef71e5e6480d7f92868329 AS final

USER nonroot:nonroot
WORKDIR /

COPY --from=build --chown=nonroot:nonroot /app /app
COPY --chown=nonroot:nonroot ./content /content

ENTRYPOINT ["/app"]
