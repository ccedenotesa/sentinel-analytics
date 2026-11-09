# Etapa de construcción (Builder)
FROM node:18-alpine AS builder

WORKDIR /app
COPY package*.json ./
RUN npm install

COPY . .
RUN npm run build

# Etapa de ejecución (Runtime)
FROM nginx:alpine

# Copiar build estático
COPY --from=builder /app/dist /usr/share/nginx/html

# Copiar plantilla de configuración de Nginx
COPY nginx.conf.template /etc/nginx/templates/default.conf.template

# Exponer puerto SSL 443
EXPOSE 443

# Comando por defecto (la imagen de nginx procesa /etc/nginx/templates/*.template automáticamente)
CMD ["nginx", "-g", "daemon off;"]
