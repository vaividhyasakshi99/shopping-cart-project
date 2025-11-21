# Shopping Cart - Full Project
This repo contains a simple shopping cart backend (Go + Gin + GORM) and a React
frontend.
## Quick start
### Backend
1. cd backend
2. go mod tidy
3. go run .
Server listens on http://localhost:8080
Create a user with POST /users, then login with POST /users/login to get a
token.
### Frontend
1. cd frontend
2. npm install
3. npm start
Frontend runs on http://localhost:3000 and expects backend at http://localhost:
8080
## Notes
- JWT secret in middleware.go. Replace in production.
- DB is SQLite `shopping.db` created automatically.