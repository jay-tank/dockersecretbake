FROM node:22-slim AS build

ARG NODE_ENV=production

WORKDIR /app
COPY . .
RUN npm ci --omit=dev

FROM node:22-slim
ENV NODE_ENV=production
COPY --from=build /app /app
CMD ["node", "index.js"]
