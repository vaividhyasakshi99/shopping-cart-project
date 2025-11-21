# Backend (Go + Gin + GORM)
## Requirements
- Go 1.18+
## How to run
1. cd backend
2. go mod tidy
3. go run .
The server will run on :8080 and use a local SQLite file `shopping.db`.
## Notes
- JWT secret is set in middleware.go variable `jwtSecret`. Replace with secure
secret for production.
- Passwords are hashed using bcrypt.
Frontend