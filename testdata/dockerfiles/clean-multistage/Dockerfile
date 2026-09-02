FROM golang:1.23 AS builder
ARG BUILD_SECRET
ARG DEPLOY_TOKEN
WORKDIR /src
COPY . .
RUN --mount=type=secret,id=build_secret go build -o /out/app .

FROM alpine:3.20
ENV APP_ENV=production
ENV LOG_LEVEL=info
COPY --from=builder /out/app /usr/local/bin/app
CMD ["/usr/local/bin/app"]
