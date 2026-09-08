FROM node:22-slim AS build

WORKDIR /app
COPY . .
RUN --mount=type=secret,id=npm_auth_token \
    NPM_AUTH_TOKEN="$(cat /run/secrets/npm_auth_token)" && \
    echo "//registry.npmjs.org/:_authToken=${NPM_AUTH_TOKEN}" > .npmrc && \
    npm ci && \
    rm .npmrc
