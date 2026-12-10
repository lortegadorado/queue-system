FROM golang:1.27 AS build
WORKDIR /app
COPY go.mod *.go ./

RUN CGO_ENABLED=0 go build -o /server

FROM alpine
COPY --from=build /server /server
CMD ["/server"]
