# E-Commerce API

A RESTful e-commerce API built with Go, Gin framework, and PostgreSQL.

## Features

- User authentication (Register/Login) with JWT
- Product CRUD operations (public and admin)
- Order management
- CORS enabled for frontend integration
- Auto-database migration
- Sample data seeding

## Tech Stack

- **Language:** Go 1.25+
- **Framework:** [Gin](https://github.com/gin-gonic/gin)
- **ORM:** [GORM](https://gorm.io/)
- **Database:** PostgreSQL
- **Authentication:** JWT (jsonwebtoken)
- **Environment:** [godotenv](https://github.com/joho/godotenv)

## Project Structure

```
backend/
├── controllers/
│   ├── auth_controller.go      # Authentication controllers
│   └── product_controller.go   # Product CRUD controllers
├── models/
│   ├── product.go              # Product, Order, OrderItem models
│   └── user.go                 # User model
├── utils/
│   └── auth.go                 # JWT auth middleware
├── .env                        # Environment variables (not in repo)
├── .env.example                # Environment template
├── .gitignore
├── go.mod                      # Go module
├── go.sum
└── main.go                     # Application entry point
```

## Prerequisites

- [Go](https://go.dev/dl/) 1.25 or higher
- [PostgreSQL](https://www.postgresql.org/) 14 or higher
- [git](https://git-scm.com/)

## Installation

### 1. Clone the repository

```bash
git clone <repository-url>
cd backend
```

### 2. Install dependencies

```bash
go mod download
```

### 3. Configure environment variables

Copy the example environment file and update with your values:

```bash
cp .env.example .env
```

Edit `.env` and set your PostgreSQL credentials:

```env
DATABASE_URL=host=localhost user=postgres password=your_password dbname=ecommerce port=5432 sslmode=disable
```

### 4. Set up the database

Create the PostgreSQL database:

```sql
CREATE DATABASE ecommerce;
```

### 5. Run the application

```bash
go run main.go
```

The server will start on `http://localhost:8080`.

## API Endpoints

### Authentication

| Method | Endpoint          | Description      | Auth Required |
|--------|-------------------|------------------|---------------|
| POST   | `/api/auth/register` | Register new user | No          |
| POST   | `/api/auth/login`    | Login user       | No          |

### Products (Public)

| Method | Endpoint         | Description       | Auth Required |
|--------|------------------|-------------------|---------------|
| GET    | `/api/products`  | Get all products  | No            |
| GET    | `/api/products/:id` | Get product by ID | No         |

### Orders (Public)

| Method | Endpoint       | Description     | Auth Required |
|--------|----------------|-----------------|---------------|
| POST   | `/api/orders`  | Create order    | No            |

### Admin Products

| Method   | Endpoint              | Description      | Auth Required |
|----------|-----------------------|------------------|---------------|
| POST     | `/api/admin/products` | Create product   | Yes (Admin)   |
| PUT      | `/api/admin/products/:id` | Update product | Yes (Admin)  |
| DELETE   | `/api/admin/products/:id` | Delete product | Yes (Admin)  |

## Sample Response

### Get Products (`GET /api/products`)

```json
[
  {
    "id": "uuid-here",
    "name": "Laptop",
    "description": "High-performance laptop",
    "price": 999.99,
    "image_url": "https://picsum.photos/400/300?random=1"
  }
]
```

## Development

### Running in development mode

```bash
go run main.go
```

### Building the application

```bash
go build -o e-commerce-api main.go
```

### Running tests

```bash
go test ./...
```

## Environment Variables

| Variable      | Description           | Default                                      |
|--------------|-----------------------|----------------------------------------------|
| `DATABASE_URL` | PostgreSQL connection | `host=localhost user=postgres password=postgres dbname=ecommerce port=5432 sslmode=disable` |

## Security Notes

- Never commit the `.env` file to version control
- Use strong, unique passwords for production databases
- Change the JWT secret for production use
- Enable SSL in production by setting `sslmode=require` in `DATABASE_URL`

## License

MIT