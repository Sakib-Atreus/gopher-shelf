# Gopher Shelf API

A simple Go REST API for managing books with **role-based authentication** (User & Admin) using **Gin**, **GORM**, and **PostgreSQL**.

---

## Features

- User registration and login
- JWT-based authentication
- Admin can create, update, delete books
- Public endpoints to list and view books
- PostgreSQL database with auto-migration

---

## Requirements

- Go >= 1.21
- PostgreSQL
- Git

---

## Installation

1. Clone the repository:

```bash
git clone https://github.com/sakib-atreus/gopher-shelf.git
cd gopher-shelf
```

2. Create a .env file:

```bash
create you own env file
```

3. Download dependencies:

```bash
go mod tidy
```

4. Run the server:

```bash
go run main.go
```

The server runs at http://localhost:8080
