# Inventory API

A RESTful API for managing inventory items built with Go, Fiber web framework, and MySQL database with JWT authentication.

## Table of Contents

- [Features](#features)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Configuration](#configuration)
- [Running the Application](#running-the-application)
- [API Endpoints](#api-endpoints)
- [Project Structure](#project-structure)
- [Testing](#testing)
- [Technologies](#technologies)

## Features

- ✅ User authentication with JWT tokens
- ✅ Create, Read, Update, Delete (CRUD) operations for inventory items
- ✅ User signup and login endpoints
- ✅ Middleware-based JWT protection for private routes
- ✅ Input validation and error handling
- ✅ MySQL database integration with GORM ORM
- ✅ Comprehensive test coverage

## Prerequisites

Before you begin, ensure you have the following installed:

- **Go** 1.26.3 or higher - [Download Go](https://golang.org/dl/)
- **MySQL** 5.7 or higher - [Download MySQL](https://www.mysql.com/downloads/)
- **Git** - [Download Git](https://git-scm.com/)

## Installation

### 1. Clone the Repository

```bash
git clone https://github.com/thanmayee43/inventoryAPI.git
cd inventoryAPI
```

### 2. Install Dependencies

```bash
go mod download
go mod tidy
```

### 3. Setup Database

Create a MySQL database:

```sql
CREATE DATABASE inventory_db;
```

## Configuration

### Environment Variables

Create a `.env` file in the project root directory with the following variables:

```env
# Database Configuration
DB_NAME=inventory_db
DB_USER=root
DB_PASSWORD=your_password
DB_HOST=localhost
DB_PORT=3306

# Application Port
PORT=3000

# JWT Secret Key
JWT_SECRET=your_jwt_secret_key_here
```

### Update `.env` File

Replace the placeholder values with your actual database credentials:
- `DB_USER`: Your MySQL username (default: `root`)
- `DB_PASSWORD`: Your MySQL password
- `DB_HOST`: Database host (default: `localhost`)
- `DB_PORT`: Database port (default: `3306`)
- `JWT_SECRET`: A strong secret key for JWT token generation

## Running the Application

### Development Mode

```bash
go run main.go
```

The server will start on `http://localhost:3000` (or the port specified in `.env`)

### Build and Run

```bash
# Build the executable
go build -o inventory-api

# Run the executable
./inventory-api
```

On Windows:
```bash
go build -o inventory-api.exe
./inventory-api.exe
```

## API Endpoints

### Base URL
```
http://localhost:3000/api/v1
```

### Authentication Endpoints (Public)

#### Sign Up
- **Method:** `POST`
- **Endpoint:** `/signup`
- **Body:**
```json
{
  "email": "user@example.com",
  "password": "securepassword",
}
```
- **Response:**
```json
{
  "message": "User created successfully",
  "token": "jwt_token_here"
}
```

#### Login
- **Method:** `POST`
- **Endpoint:** `/login`
- **Body:**
```json
{
  "email": "user@example.com",
  "password": "securepassword"
}
```
- **Response:**
```json
{
  "message": "Login successful",
  "token": "jwt_token_here"
}
```

### Item Endpoints (Protected - Requires JWT Token)

Add the JWT token to the Authorization header:
```
Authorization: Bearer <your_jwt_token>
```

#### Get All Items
- **Method:** `GET`
- **Endpoint:** `/items`
- **Response:**
```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Item Name",
    "price": 29.99,
    "quantity": 100,
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
]
```

#### Get Item by ID
- **Method:** `GET`
- **Endpoint:** `/items/:id`
- **Example:** `/items/550e8400-e29b-41d4-a716-446655440000`
- **Response:** Single item object

#### Create Item
- **Method:** `POST`
- **Endpoint:** `/items`
- **Body:**
```json
{
  "name": "New Item",
  "price": 49.99,
  "quantity": 50
}
```
- **Response:**
```json
{
  "message": "Item created successfully",
  "item": { ... }
}
```

#### Update Item
- **Method:** `PUT`
- **Endpoint:** `/items/:id`
- **Body:**
```json
{
  "name": "Updated Item Name",
  "price": 59.99,
  "quantity": 75
}
```
- **Response:**
```json
{
  "message": "Item updated successfully",
  "item": { ... }
}
```

#### Delete Item
- **Method:** `DELETE`
- **Endpoint:** `/items/:id`
- **Response:**
```json
{
  "message": "Item deleted successfully"
}
```

## Project Structure

```
inventoryAPI/
├── database/           # Database initialization and connection
│   └── database.go
├── handlers/          # HTTP request handlers
│   └── handlers.go
├── middlewares/       # Middleware functions (JWT auth)
│   └── middlewares.go
├── models/           # Data models and structures
│   ├── error_response.go
│   ├── helper.go
│   ├── item.go
│   ├── item_request.go
│   ├── response.go
│   ├── user.go
│   └── user_request.go
├── routes/           # API route definitions
│   └── routes.go
├── services/         # Business logic services
│   ├── auth.go
│   └── services.go
├── utils/            # Utility functions
│   ├── auth.go
│   ├── faker.go
│   └── utils.go
├── main.go           # Application entry point
├── main_test.go      # Test suite
├── go.mod            # Go module definition
├── go.sum            # Go dependencies checksum
├── .env              # Environment variables
├── .gitignore        # Git ignore rules
└── README.md         # This file
```

## Testing

Run all tests:

```bash
go test ./...
```

Run tests with verbose output:

```bash
go test -v ./...
```

Run a specific test file:

```bash
go test -v main_test.go
```

## Technologies

- **Go** - Programming language
- **Fiber** - Fast and lightweight web framework
- **GORM** - Object-relational mapping library
- **MySQL** - Relational database
- **JWT** - JSON Web Tokens for authentication
- **Validator** - Data validation library
- **Faker** - Fake data generation for testing

## Dependencies

Key dependencies used in this project:

| Package | Purpose |
|---------|---------|
| `github.com/gofiber/fiber/v2` | Web framework |
| `github.com/gofiber/jwt/v3` | JWT middleware |
| `gorm.io/gorm` | ORM library |
| `gorm.io/driver/mysql` | MySQL driver |
| `github.com/golang-jwt/jwt/v4` | JWT implementation |
| `github.com/bxcodec/faker/v3` | Fake data generation |
| `github.com/go-playground/validator/v10` | Input validation |

## Common Issues and Solutions

### Database Connection Error
**Error:** `failed to connect to database`
- Ensure MySQL is running
- Verify database credentials in `.env`
- Check if the database exists

### Port Already in Use
**Error:** `listen tcp :3000: bind: An attempt was made to reuse a socket that is in TIME_WAIT state`
- Change the `PORT` in `.env` to an available port
- Or wait a minute for the port to be released

### JWT Token Invalid
**Error:** `invalid token`
- Ensure the token is included in the `Authorization` header with `Bearer ` prefix
- Verify the token hasn't expired
- Check that `JWT_SECRET` in `.env` matches what was used to generate the token

## License

This project is open source and available under the MIT License.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Support

For issues or questions, please create an issue on the GitHub repository.

---

**Made with ❤️ by Thanmayee**
