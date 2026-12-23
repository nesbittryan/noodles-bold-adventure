FROM golang:1.25-alpine AS build
WORKDIR /src
COPY . .
RUN go test ./internal/... && go run ./cmd/build

FROM nginx:alpine
COPY --from=build /src/dist/noodles-bold-adventure.html /usr/share/nginx/html/index.html
