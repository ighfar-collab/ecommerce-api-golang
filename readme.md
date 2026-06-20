# E-Commerce REST API

RESTful API untuk sistem E-Commerce yang dibangun menggunakan Golang, Gin Framework, GORM, MySQL, dan JWT Authentication.

## Features

- User Registration
- User Login
- JWT Authentication
- Category Management
- Product Management
- Shopping Cart
- Checkout Order
- MySQL Database Integration
- Docker Support
- RESTful API Architecture

## Tech Stack

- Golang
- Gin Framework
- GORM
- MySQL
- JWT Authentication
- bcrypt Password Hashing
- Godotenv

## Project Structure

```bash
ecommerce/
│
├── cmd/
│   └── main.go
│
├── config/
│   └── database.go
│
├── controllers/
│   ├── auth.go
│   ├── category.go
│   ├── product.go
│   ├── cart.go
│   └── order.go
│
├── middleware/
│   ├── auth.go
│   └── admin.go
│
├── models/
│   ├── user.go
│   ├── category.go
│   ├── product.go
│   ├── cart.go
│   └── order.go
│
├── routes/
│   └── routes.go
│
├── .env
├── go.mod
└── README.md
```

## Installation

### Clone Repository

```bash
git clone https://github.com/username/ecommerce-api-golang.git
cd ecommerce-api-golang
```

### Install Dependencies

```bash
go mod tidy
```

### Create Database

```sql
CREATE DATABASE ecommerce;
```

### Configure Environment

Create `.env`

```env
DB_USER=root
DB_PASS=
DB_HOST=localhost
DB_PORT=3306
DB_NAME=ecommerce

JWT_SECRET=mysecretkey
PORT=8080
```

### Run Application

```bash
go run cmd/main.go
```

Server will run on:

```bash
http://localhost:8080
```

---

# API Endpoints

## Authentication

### Register

```http
POST /api/register
```

Request

```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "password123"
}
```

### Login

```http
POST /api/login
```

Request

```json
{
  "email": "john@example.com",
  "password": "password123"
}
```

Response

```json
{
  "token": "jwt_token_here"
}
```

---

## Categories

### Create Category

```http
POST /api/categories
```

### Get Categories

```http
GET /api/categories
```

---

## Products

### Create Product

```http
POST /api/products
```

### Get Products

```http
GET /api/products
```

### Get Product By ID

```http
GET /api/products/:id
```

### Update Product

```http
PUT /api/products/:id
```

### Delete Product

```http
DELETE /api/products/:id
```

---

## Cart

### Add To Cart

```http
POST /api/cart
```

### Get Cart

```http
GET /api/cart
```

### Remove Cart Item

```http
DELETE /api/cart/:id
```

---

## Order

### Checkout

```http
POST /api/orders
```

---

# Authentication

Protected endpoints require JWT token.

Example:

```http
Authorization: Bearer YOUR_TOKEN
```

---

# Database Schema

## Users

| Field    | Type    |
| -------- | ------- |
| id       | bigint  |
| name     | varchar |
| email    | varchar |
| password | varchar |

## Categories

| Field | Type    |
| ----- | ------- |
| id    | bigint  |
| name  | varchar |

## Products

| Field       | Type    |
| ----------- | ------- |
| id          | bigint  |
| name        | varchar |
| price       | decimal |
| category_id | bigint  |

## Cart

| Field      | Type   |
| ---------- | ------ |
| id         | bigint |
| user_id    | bigint |
| product_id | bigint |
| quantity   | int    |

## Orders

| Field   | Type    |
| ------- | ------- |
| id      | bigint  |
| user_id | bigint  |
| total   | decimal |

---

# Future Improvements

- Swagger Documentation
- Unit Testing
- Redis Caching
- Pagination
- Search & Filter Products
- CI/CD GitHub Actions
- Clean Architecture
- PostgreSQL Support

---

# Author

**Ighfar Ilaina**

Backend Developer

GitHub:
https://github.com/ighfar-collab
