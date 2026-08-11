FROM node:20-alpine

WORKDIR /app

# Cache package dependencies
COPY package.json package-lock.json* ./

RUN npm install

# Copy source code
COPY . .

# Expose Vite development server port
EXPOSE 5173

# Start development server
CMD ["npm", "run", "dev"]
