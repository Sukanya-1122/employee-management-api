# Employee Management System – REST API

A RESTful API built using **Go (Golang), Gin, PostgreSQL, GORM, and Swagger** to manage employee records.

## Project Overview

The Employee Management System provides APIs to perform CRUD (Create, Read, Update, Delete) operations on employee records. It uses PostgreSQL for data storage and Swagger UI for API documentation and testing.

## Technologies Used

- **Programming Language:** Go (Golang)
- **Web Framework:** Gin
- **Database:** PostgreSQL
- **ORM:** GORM
- **API Documentation:** Swagger
- **Environment Configuration:** godotenv

## Features

- Create a new employee
- Retrieve all employees
- Retrieve an employee by ID
- Update employee details
- Delete an employee
- PostgreSQL database integration
- Automatic database migration using GORM
- Interactive API documentation using Swagger UI

## Project Structure

```text
Employee-management-system/
│
├── config/
│   └── database.go
│
├── controllers/
│   └── employee_controller.go
│
├── models/
│   └── employee.go
│
├── routes/
│   └── employee_routes.go
│
├── docs/
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
│
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
├── main.go
└── README.md
```

## Employee Details

Each employee record contains:

- ID
- Name
- Email
- Department
- Designation
- Salary
- Created At
- Updated At

## API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/employees/` | Create employee |
| GET | `/api/employees/` | Get all employees |
| GET | `/api/employees/{id}` | Get employee by ID |
| PUT | `/api/employees/{id}` | Update employee |
| DELETE | `/api/employees/{id}` | Delete employee |

## Installation and Setup

### 1. Clone the Repository

```bash
git clone <your-github-repository-url>
cd Employee-management-system
```

### 2. Install Dependencies

```bash
go mod tidy
```

### 3. Configure Environment Variables

Create a `.env` file in the project root using `.env.example` as a reference.

Add your PostgreSQL database configuration:

```env
DB_HOST=127.0.0.1
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=employee_management
DB_PORT=5432
```

### 4. Generate Swagger Documentation

```bash
go run github.com/swaggo/swag/cmd/swag init
```

### 5. Run the Application

```bash
go run .
```

The API server runs at:

`http://localhost:8080`

## Swagger API Documentation

Open the following URL in your browser after starting the server:

`http://localhost:8080/swagger/index.html`

Swagger UI allows you to explore and test all available API endpoints.

## Testing

The API endpoints were tested using:

- Postman
- Swagger UI

All five CRUD operations were successfully tested.

## Database

PostgreSQL is used to store employee information. GORM handles database operations and automatic table migration.

## Author

**Sukanya T**

B.Tech – Artificial Intelligence and Data Science