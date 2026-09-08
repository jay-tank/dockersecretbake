FROM node:22-slim AS build

ARG NPM_AUTH_TOKEN

WORKDIR /app
COPY . .
RUN echo "//registry.npmjs.org/:_authToken=${NPM_AUTH_TOKEN}" > .npmrc \
    && npm ci \
    && rm .npmrc
