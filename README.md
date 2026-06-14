# Review Fraud Detection API

Backend service for collecting product reviews and detecting potentially fraudulent review activity.

This project is being built to learn backend development concepts such as REST APIs, database design, PostgreSQL integration, and fraud detection techniques using Go.

## Tech Stack

* Go
* Gin (HTTP framework)
* PostgreSQL
* pgx
* golang-migrate

## Features Implemented

* Create a review
* Get review by ID
* PostgreSQL database integration
* Database migrations
* UUID-based review identification

## API Endpoints

### Create Review

```http
POST /reviews
```

Example request body:

```json
{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "product_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
    "event_id": "evt_001",
    "rating": 5,
    "review_text": "Excellent product!"
}
```

### Get Review by ID

```http
GET /reviews/:id
```

Example:

```bash
curl http://localhost:8080/reviews/{review_id}
```

## Database Schema

Current entities:

* Users
* Sellers
* Products
* Reviews

The review table stores:

* Review ID
* User ID
* Product ID
* Event ID
* Rating
* Review text
* IP address
* Submission timestamp

## Running the Project

Clone the repository:

```bash
git clone https://github.com/riteshdhurwey/review-fraud-detection-api.git

cd review-fraud-detection-api
```

Set up environment variables:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=mydb
```

Run database migrations:

```bash
migrate -path ./migrations \
-database "postgres://postgres:password@localhost:5432/mydb?sslmode=disable" up
```

Start the server:

```bash
go run .
```

The API will be available at:

```
http://localhost:8080
```

## Planned Features

* Get reviews by product
* Pagination support
* Update and delete reviews
* User review history
* Fraud score generation
* Detection of suspicious review patterns
* Rate limiting and authentication

## Learning Goals

This project is focused on improving understanding of:

* Building REST APIs in Go
* Working with PostgreSQL
* Database migrations
* Backend project structure
* Designing fraud detection systems
* Writing maintainable backend code

```
```
