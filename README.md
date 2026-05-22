# Recipe Hub RESTful API

A simple RESTful API for managing recipes and ingredients, built with Go following Clean Architecture principles.

## Features
- **User Management**: Simple registration and retrieval.
- **Recipe Management**: Full CRUD (Create, Read, Update, Delete) operations.
- **Ingredient Tracking**: Detailed ingredient lists for every recipe.
- **Security**: 
  - API Key Authentication via `X-API-Key` header.
  - Ownership protection: Users can only modify or delete their own recipes (checked via `X-User-ID`).
- **Input Validation**: Strict validation for all requests.
- **Environment-based configuration**: Easily switch between environments using `.env`.

## Tech Stack
- **Language**: Go 1.26+
- **Framework/Router**: `httprouter`
- **Database**: MySQL
- **Logging**: `logrus`
- **Configuration**: `viper`
- **Validation**: `go-playground/validator`
- **Testing**: JetBrains HTTP Client (`.http` files)

## Prerequisites
- Go 1.26 or later
- MySQL Database

## Setup
1. **Clone the repository**:
   ```bash
   git clone https://github.com/JonathanGunawan30/recipe-hub
   cd recipe-hub
   ```
2. **Environment Configuration**:
   Create a `.env` file based on `.env.example`:
   ```bash
   cp .env.example .env
   ```
   Update the database credentials and `X_API_KEY` in the `.env` file.

3. **Database Setup**:
   - Create a database named `recipe_hub` in MySQL.
   - Run the migrations found in `database/migrations/` (Up SQL files).

4. **Run the Application**:
   ```bash
   go run cmd/main.go
   ```
   The server will start on port `3000` (default).

## Testing
You can perform manual testing using the JetBrains HTTP Client.
- Open `test/manual-test.http`.
- Configure the `@api_key` and `@user_id` variables at the top of the file.
- Run requests directly from your IDE.

## API Documentation
The API specification is available in `docs/api.json` (OpenAPI format).
Current Endpoints:
- `POST /api/users` - Register a new user
- `GET /api/users` - Get all users
- `GET /api/recipes` - List all recipes
- `POST /api/recipes` - Create a recipe (Requires `X-User-ID`)
- `GET /api/recipes/:id` - Get recipe details
- `PUT /api/recipes/:id` - Update a recipe (Requires `X-User-ID`)
- `DELETE /api/recipes/:id` - Delete a recipe (Requires `X-User-ID`)
