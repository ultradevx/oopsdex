# Oopsdex example: A password is written into a Docker image
#
# Open this file in VS Code with the Oopsdex extension. The ENV DB_PASSWORD
# line below is underlined. Move the mouse over it to read why.

FROM node:22-slim

WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci --omit=dev
COPY . .

ENV NODE_ENV=production
ENV DB_HOST=10.0.0.5
ENV DB_USER=shop
ENV DB_PASSWORD=Winter2024

USER node
EXPOSE 3000
CMD ["node", "server.js"]
