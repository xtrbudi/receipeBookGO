# receipeBookGO
mini project

# Go Mini Project with SQL Server

A simple Go mini project that demonstrates basic CRUD operations using a SQL Server database.

## Table of Contents

- [Features](#features)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Configuration](#configuration)
- [Usage](#usage)

## Features

- Connects to a SQL Server database
- Supports basic create and read
- Simple structure for learning and expanding

## Prerequisites

- Go (>= 1.18)
- SQL Server database (local or remote)

## Installation

Clone the repository and install dependencies:
```bash
cd TestProject
go mod tidy
```

## Configuration

Configure your database connection in `configs/database.go`.

Example DSN:
```go
connString := "sqlserver://user:pass@localhost:1433?database=goDb"
```

## Usage

Start SQL Server and ensure the database is accessible.

Run the Go project:
```bash
go run main.go
```
