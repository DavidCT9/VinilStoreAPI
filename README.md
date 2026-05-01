# Vinyl Store API

## Project Description
This project is an API developed in Golang using the Gin framework that manages the inventory of a Vinyl Store (similar to Merchbar). It supports token-based authentication, handles multiple concurrent users safely using Mutexes, and allows for basic inventory management.

## Instructions to Download, Run, and Connect

### 1. Download the Code
Clone the repository to your local machine:
`git clone https://github.com/DavidCT9/VinylStoreAPI.git`
`cd VinylStoreAPI`

### 2. Run the Server
Ensure you have Go installed on your machine. Start the server by running the main and backend files:
`go run main.go backend.go vinyl.go`

*(Alternatively, you can simply run `go run .`)*
The server will start on `http://localhost:8080`.

### 3. Connect Clients
You can connect to the API using tools like `curl`, Postman, or Insomnia. Default users are already initialized for testing:
* `admin` / `admin123`
* `user` / `user123`
* `guest` / `guest123`

## Usage of Every Endpoint

### Register
* **Endpoint:** `POST /register`
* **Description:** Register a new user to the system.
* **Example:**
  `curl -X POST http://localhost:8080/register -H "Content-Type: application/json" -d '{"username": "newuser", "password": "password123"}'`

### Login
* **Endpoint:** `GET /login`
* **Description:** Authenticate using Basic Auth to receive an access token.
* **Example:**
  `curl -u username:password http://localhost:8080/login`
* **Note:** Save the `"token"` from the response to use in the Authorization header for all protected endpoints.

### Logout
* **Endpoint:** `GET /logout`
* **Description:** Revoke the user's active token.
* **Example:**
  `curl -H "Authorization: Bearer <ACCESS_TOKEN>" http://localhost:8080/logout`

### Get Albums
* **Endpoint:** `GET /albums`
* **Description:** Retrieve a JSON array of all albums currently in the store.
* **Example:**
  `curl -H "Authorization: Bearer <ACCESS_TOKEN>" http://localhost:8080/albums`

### Get Album by ID
* **Endpoint:** `GET /albums/:id`
* **Description:** Retrieve a specific album by its ID.
* **Example:**
  `curl -H "Authorization: Bearer <ACCESS_TOKEN>" http://localhost:8080/albums/3`

### Create Album
* **Endpoint:** `POST /createAlbum`
* **Description:** Add a new vinyl album to the inventory.
* **Example:**
  `curl -X POST http://localhost:8080/createAlbum -H "Authorization: Bearer <ACCESS_TOKEN>" -H "Content-Type: application/json" -d '{"id": 4, "title": "Kind of Blue", "artist": "Miles Davis", "price": 45.99}'`

### System Status
* **Endpoint:** `GET /status`
* **Description:** Check the overall system status and verify your logged-in user details.
* **Example:**
  `curl -H "Authorization: Bearer <ACCESS_TOKEN>" http://localhost:8080/status`

## Features for Future Work
1. **Persistent Database Integration:** Replace the current in-memory maps (`sync.Map` and Mutexes) with a relational database (like PostgreSQL or MySQL) to ensure inventory and user data persist across server restarts.
2. **Role-Based Access Control (RBAC):** Implement user roles so that only 'Admin' users have the authorization to create or modify albums, while standard users are restricted to read-only access (getting albums).
3. **Advanced Querying and Filtering:** Allow users to pass query parameters to the `/albums` endpoint to filter by artist, sort by price, or search for titles using partial string matching.