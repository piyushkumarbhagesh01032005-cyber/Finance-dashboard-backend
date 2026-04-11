# Finance Dashboard Backend

A RESTful backend API for managing financial records with role-based access control.  
This project is built using Go, Gin Framework, PostgreSQL, and GORM ORM.

The system allows users to manage financial transactions and provides dashboard analytics such as total income, expenses, and balance.

---

## 🚀 Features

- User Registration & Login
- JWT Authentication
- Role-Based Access Control (Admin, Analyst, Viewer)
- Financial Records Management
- Dashboard Summary APIs
- Swagger API Documentation
- Input Validation & Error Handling

---

## 🛠 Tech Stack

- **Language:** Go (Golang)
- **Framework:** Gin
- **Database:** PostgreSQL
- **ORM:** GORM
- **Authentication:** JWT
- **API Documentation:** Swagger

---

## 📂 Project Structure

```
finance-dashboard-backend

config
   database.go

models
   user.go
   record.go

controllers
   authController.go
   recordController.go
   dashboardController.go

services
   authService.go
   recordService.go
   dashboardService.go

repositories
   userRepository.go
   recordRepository.go

middleware
   authMiddleware.go
   roleMiddleware.go

routes
   routes.go

utils
   jwt.go
   hash.go
   response.go

main.go
go.mod```

---

## ⚙️ Installation & Setup

### 1 Clone the repository

```bash
git clone https://github.com/yourusername/finance-dashboard-backend.git
cd finance-dashboard-backend
```

### 2 Install dependencies

```bash
go mod tidy
```

### 3 Setup PostgreSQL Database

Create a PostgreSQL database and update database credentials in:

```
config/database.go
```

Example configuration:

```
host=localhost
user=postgres
password=yourpassword
dbname=finance_db
port=5432
```

### 4 Run the server

```
go run main.go
```

Server will start on:

```
http://localhost:5433
```

---

## 📑 API Documentation (Swagger)

Generate swagger docs:

```
swag init
```

Open Swagger UI:

```
http://localhost:5433/swagger/index.html
```

---

## 🔑 API Endpoints

### Authentication

| Method | Endpoint | Description |
|------|------|------|
POST | /api/register | Register new user
POST | /api/login | Login user

---

### Financial Records

| Method | Endpoint | Description |
|------|------|------|
POST | /api/records | Create financial record
GET | /api/records | Get all records
DELETE | /api/records/:id | Delete record (Admin only)

---

### Dashboard

| Method | Endpoint | Description |
|------|------|------|
GET | /api/dashboard | Get financial summary

---

## 🔐 Role Based Access

The system supports three roles:

- **Viewer** → Can only view dashboard data
- **Analyst** → Can view records and insights
- **Admin** → Full access to manage records and users

---

## ⚠️ Validation & Error Handling

- Proper HTTP status codes
- Input validation
- Structured JSON responses
- Error handling middleware

---

## 📌 Future Improvements

- Pagination
- Search & Filters
- Unit Testing
- Rate Limiting
- Docker Support

---

## 👨‍💻 Author

Developed as part of a backend development internship assignment.
