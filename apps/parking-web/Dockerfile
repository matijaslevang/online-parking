# Development image: runs the Vite dev server. Source is mounted by docker compose.
FROM node:24-alpine
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
EXPOSE 5173
# Docker Compose mounts an anonymous node_modules volume in development. Keep it
# synchronized with the committed lockfile so new dependencies are available.
CMD ["sh", "-c", "npm ci && npm run dev"]
