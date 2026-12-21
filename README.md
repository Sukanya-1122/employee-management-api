# Employee Management API

A RESTful Employee Management API developed using Go, Gin, PostgreSQL, and GORM. It provides CRUD operations to manage employee records and includes Swagger API documentation.

## Technologies Used

- Go
- Gin Framework
- PostgreSQL
- GORM
- Swagger
- REST API

## Features

- Create a new employee
- Retrieve all employees
- Retrieve an employee by ID
- Update employee details
- Delete an employee
- PostgreSQL database integration
- Swagger API documentation

## Project Structure

```text
employee-management-api/
├── config/
│   └── database.go
├── controllers/
│   └── employee_controller.go
├── docs/
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── models/
│   └── employee.go
├── routes/
│   └── employee_routes.go
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
├── main.go
└── README.md
```

## API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/employees/` | Create employee |
| GET | `/api/employees/` | Get all employees |
| GET | `/api/employees/:id` | Get employee by ID |
| PUT | `/api/employees/:id` | Update employee |
| DELETE | `/api/employees/:id` | Delete employee |

## Setup and Installation

1. Install Go and PostgreSQL.
2. Clone the repository:

```bash
git clone https://github.com/Sukanya-1122/employee-management-api.git
cd employee-management-api
```

3. Install dependencies:

```bash
go mod download
```

4. Create a `.env` file using `.env.example` as a reference. Add your own database credentials locally.

5. Run the application:

```bash
go run .
```

## Swagger Documentation

After starting the server, open:

http://localhost:8080/swagger/index.html

## Testing

```bash
go test ./...
go vet ./...
```

## Author

**Sukanya T**  
B.Tech – Artificial Intelligence and Data 
## API Documentation Screenshots

### Swagger UI Overview
![Swagger UI Overview](screenshots/swagger-overview.png)

### Create Employee Request
![Create Employee Request](screenshots/swagger-create-employee.png)

### POST - Create Employee
![POST - Create Employee](screenshots/swagger-post.png)

### PUT - Update Employee
![PUT - Update Employee](screenshots/swagger-put.png)

### DELETE - Delete Employee
![DELETE - Delete Employee](screenshots/swagger-delete.png)