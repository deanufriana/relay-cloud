FROM node:24-alpine AS builder
WORKDIR /app

# Pin vite-plus to match web/package.json so Docker and local stay in sync.
RUN npm install -g vite-plus@1.12.0

COPY package.json package-lock.json ./
RUN vp install --frozen-lockfile

COPY . .
RUN vp check && vp run type-check && vp test --run && vp run build

FROM nginx:alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /app/dist /usr/share/nginx/html

EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
