<img src="https://cdn.jsdelivr.net/gh/devicons/devicon/icons/go/go-original.svg" alt="Go" width="50"/>&nbsp;&nbsp;<img src="https://raw.githubusercontent.com/gin-gonic/logo/master/color.png" alt="Gin" width="50"/>&nbsp;&nbsp;<img src="https://cdn.jsdelivr.net/gh/devicons/devicon/icons/postgresql/postgresql-original.svg" alt="PostgreSQL" width="50"/>&nbsp;&nbsp;<img src="https://cdn.worldvectorlogo.com/logos/jwt-3.svg" alt="JWT" width="50"/>

# Taskor API

[![Go Version](https://img.shields.io/badge/go-1.25.5-blue.svg)](https://golang.org/)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](https://opensource.org/licenses/MIT)

A robust RESTful API for a task management application built with Go, Gin, and PostgreSQL featuring JWT authentication.

## Features

*   **User Authentication:** Secure user registration and login with JWT authentication.
*   **Task Management:** Full CRUD (Create, Read, Update, Delete) functionality for tasks.
*   **Layered Architecture:** A clean and maintainable codebase with a clear separation of concerns (handlers, repositories, models).
*   **Database Migrations:** Easy-to-manage database schema changes with `golang-migrate`.
*   **Live Reloading:** A seamless development experience with live reloading thanks to `air`.

## Technologies Used

*   **Go:** A fast and efficient programming language, perfect for building high-performance APIs.
*   **Gin:** A lightweight and flexible web framework for Go.
*   **PostgreSQL:** A powerful and reliable open-source relational database.
*   **pgx:** A high-performance PostgreSQL driver for Go.
*   **JWT (JSON Web Tokens):** A standard for creating access tokens that are signed and trusted.
*   **golang-migrate:** A powerful tool for managing database migrations.
*   **air:** A live-reloading tool for Go applications.

## Getting Started

### Prerequisites

*   Go (version 1.25.5 or higher)
*   PostgreSQL
*   `migrate` CLI tool
*   `air` live-reloading tool

### Installation

1.  **Clone the repository:**

    ```sh
    git clone https://github.com/zineeddinehazi/taskor.git
    cd taskor
    ```

2.  **Create a `.env` file:** Create a `.env` file in the root of the project with the following environment variables:

    ```
    DATABASE_URL=postgres://user:password@localhost:5432/dbname?sslmode=disable
    PORT=8080
    JWT_SECRET=your_jwt_secret
    ```

3.  **Run database migrations:**

    ```sh
    make migrate_up
    ```

### Running the Application

*   **Development Mode (with live reloading):**

    ```sh
    air
    ```

*   **Production Mode:**

    ```sh
    go run ./cmd/api/main.go
    ```

### Running with Docker Compose

No local Go/PostgreSQL/`migrate` install required. Create a `.env.docker` file in the project root (same variables as `.env`, but with `DATABASE_URL` pointing at the `db` service instead of `localhost`):

```
DATABASE_URL=postgresql://postgres:postgres@db:5432/taskor_api?sslmode=disable
PORT=8080
JWT_SECRET=your_jwt_secret
```

Then start everything (PostgreSQL, migrations, and the API) with:

```sh
docker compose up -d --build
```

The API will be available at `http://localhost:8080`.

## API Endpoints

### Authentication

| Method | Endpoint         | Description      |
| ------ | ---------------- | ---------------- |
| `POST` | `/auth/register` | Register a new user |
| `POST` | `/auth/login`    | Login a user     |

### Tasks (Requires Authentication)

| Method  | Endpoint    | Description          |
| ------- | ----------- | -------------------- |
| `POST`  | `/tasks`    | Create a new task    |
| `GET`   | `/tasks`    | Get all tasks        |
| `GET`   | `/tasks/:id`| Get a task by ID     |
| `PATCH` | `/tasks/:id`| Update a task by ID  |
| `DELETE`| `/tasks/:id`| Delete a task by ID  |

## Contributing

Contributions are welcome! Please feel free to submit a pull request or open an issue.

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
