# 🚀 Go Todo API

A RESTful API for managing todos with user authentication, built with Go, Gin, PostgreSQL, and Redis.

## ✨ Features

- 🔐 **User Authentication**: JWT-based auth with access/refresh tokens
- 📝 **Todo Management**: CRUD operations for todos
- 👑 **Role-based Access**: User and admin roles
- ⚡ **Caching**: Redis integration for performance
- 🗄️ **Database**: PostgreSQL with GORM ORM

## 🏗️ Architecture & Best Practices

- 🔄 **Dependency Injection**: Clean separation of concerns with DI pattern
- 📚 **Repository Pattern**: Abstracted data access layer for testability
- 🎯 **Clean Architecture**: Handlers → Services → Repositories → Database
- 🛡️ **Middleware**: Authentication, logging, and CORS handling
- 🔒 **Security**: JWT tokens, password hashing, role-based authorization
- ⚡ **Performance**: Redis caching for improved response times

## 🛠️ Tech Stack

- 🐹 **Backend**: Go 1.25.1, Gin framework
- 🐘 **Database**: PostgreSQL with GORM
- 🔴 **Cache**: Redis
- 🔑 **Authentication**: JWT tokens
- 🔒 **Password Hashing**: bcrypt

## 📁 Project Structure

```
├── database/        # 🗄️ Database and Redis connections
├── handlers/        # 🎯 HTTP request handlers
├── middleware/      # 🛡️ Authentication and logging middleware
├── models/          # 📊 Data models (User, Todo)
├── repositories/    # 💾 Data access layer
├── router/          # 🛣️ Route definitions
├── services/        # ⚙️ Business logic
└── utils/           # 🔧 Utilities (JWT, bcrypt)
```

## 🔌 API Endpoints

### 🔐 Authentication
- `POST /auth/register` - User registration
- `POST /auth/login` - User login
- `GET /auth/refresh` - Refresh access token

### 📝 Todos (Protected)
- `GET /todo/` - Get user's todos
- `POST /todo/` - Create new todo
- `GET /todo/:id` - Get specific todo
- `PUT /todo/:id` - Update todo
- `DELETE /todo/:id` - Delete todo

### 👤 Users (Protected)
- `GET /user/` - Get current user profile
- `PUT /user/` - Update user profile
- `DELETE /user/` - Delete user account

### 👑 Admin (Admin only)
- `GET /admin/todos` - Get all todos
- `GET /admin/users` - Get all users

## 🚀 Setup

1. **📋 Prerequisites**
   - Go 1.25.1+
   - PostgreSQL
   - Redis

2. **⚙️ Environment Variables**
   Create a `.env` file:
   ```
   DB_URL=postgres://username:password@localhost:5432/todo_app?sslmode=disable
   ```

3. **▶️ Run the application**
   ```bash
   go mod tidy
   go run main.go
   ```

The server will start on port 8080. 🌐

## 🔑 Authentication

The API uses JWT tokens stored in HTTP-only cookies:
- 🎫 Access token: 1 hour expiry
- 🔄 Refresh token: 24 hours expiry

Include cookies in requests or use the Authorization header for protected endpoints.