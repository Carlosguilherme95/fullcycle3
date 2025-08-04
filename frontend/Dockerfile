FROM node:18-alpine AS builder

WORKDIR /app

# Copiar arquivos de dependências
COPY package*.json ./

# Instalar dependências do projeto
RUN npm install

# Copiar código fonte
COPY . .

# Construir aplicação React
RUN npm run build

# Imagem final
FROM nginx:alpine

# Copiar arquivos construídos
COPY --from=builder /app/build /usr/share/nginx/html

# Copiar configuração do nginx
COPY nginx.conf /etc/nginx/nginx.conf

# Expor porta HTTP
EXPOSE 3000

# Comando de execução
CMD ["nginx", "-g", "daemon off;"] 