# QLess — Smart Queue Management Platform

> A backend system for managing digital queues, issuing tokens, and allowing customers to track queue status without waiting in a physical line.

QLess is a Go-based queue management backend designed around a simple problem: **customers should be able to join and track a service queue without physically standing in it.**

The system provides APIs for administrators to create and manage queues while maintaining token state, queue status, and waiting information using PostgreSQL.

---

## Why QLess?

Traditional queues require customers to remain physically present while waiting for their turn.

QLess moves the queue into a backend-managed digital workflow:

```text
Customer
   │
   │ Join Queue
   ▼
┌──────────────┐
│    QLess     │
│    Server    │
└──────┬───────┘
       │
       ▼
   Get Token
       │
       ▼
Track Queue Status
       │
       ▼
Wait for Service
```

The backend maintains the state of queues and tokens so the current queue position can be managed centrally.

---

# Architecture

QLess follows a layered backend architecture:

```text
                    ┌──────────────┐
                    │    Client    │
                    └──────┬───────┘
                           │
                           ▼
                    ┌──────────────┐
                    │    Routes    │
                    └──────┬───────┘
                           │
                           ▼
                    ┌──────────────┐
                    │   Handlers   │
                    └──────┬───────┘
                           │
                           ▼
                    ┌──────────────┐
                    │   Services   │
                    │ Business     │
                    │    Logic     │
                    └──────┬───────┘
                           │
                           ▼
                    ┌──────────────┐
                    │ Repository   │
                    │ Data Access  │
                    └──────┬───────┘
                           │
                           ▼
                    ┌──────────────┐
                    │  PostgreSQL  │
                    └──────────────┘
```

The application entry point initializes the PostgreSQL connection, repository, service layer, handlers, and routes before starting the HTTP server.

---

# Core Workflow

## 1. Queue Creation

An administrator creates a queue.

```text
Admin
  │
  ▼
Create Queue
  │
  ▼
Queue stored in PostgreSQL
  │
  ▼
Queue becomes available
```

Each queue maintains information such as:

* Queue name
* Current token
* Average waiting time
* Queue status

These fields are represented directly in the PostgreSQL schema.

---

## 2. Customer Joins Queue

A customer selects an available queue and joins it.

```text
Customer
   │
   ▼
Select Queue
   │
   ▼
Join Queue
   │
   ▼
Generate Token
   │
   ▼
Token Status = WAITING
```

Tokens are associated with their queue through a foreign-key relationship in PostgreSQL.

---

## 3. Queue Processing

As the queue progresses, token state changes.

```text
WAITING
   │
   ▼
CALLED / PROCESSING
   │
   ▼
COMPLETED
```

The queue itself also maintains an overall status such as:

```text
OPEN
CLOSED
```

---

# Data Model

The current schema contains three core entities:

```text
┌──────────────┐
│    Admin     │
└──────────────┘

┌──────────────┐
│    Queue     │
├──────────────┤
│ id           │
│ name         │
│ currentToken │
│ averageWait  │
│ status       │
└──────┬───────┘
       │
       │ 1:N
       ▼
┌──────────────┐
│    Token     │
├──────────────┤
│ id           │
│ queueID      │
│ tokenNumber  │
│ status       │
└──────────────┘
```

The schema defines `queues` and `tokens` with a foreign-key relationship from each token to its queue.

---

# Features

### Queue Management

* Create queues
* Maintain queue status
* Track current token
* Track estimated average waiting time

### Token Management

* Generate queue tokens
* Associate tokens with queues
* Track token status
* Progress customers through the queue

### Authentication

* JWT-based authentication
* Protected application routes
* Middleware-based request handling

### Backend

* REST API architecture
* Layered application design
* PostgreSQL persistence
* Repository pattern for data access
* Service layer for business logic
* Centralized configuration

---

# Project Structure

```text
QLess/
│
├── cmd/
│   └── server/
│       └── main.go
│
├── db/
│   └── schema.sql
│
├── internals/
│   ├── config/
│   ├── database/
│   ├── handlers/
│   ├── middleware/
│   ├── models/
│   ├── repository/
│   ├── routes/
│   ├── services/
│   └── utils/
│
├── dockerfile
├── go.mod
├── go.sum
└── Readme.md
```

The repository currently uses this separation between HTTP handlers, services, repositories, models, routes, middleware, configuration, and database components.

---

# Technology Stack

| Technology     | Purpose                     |
| -------------- | --------------------------- |
| **Go**         | Backend application         |
| **REST APIs**  | Client-server communication |
| **PostgreSQL** | Persistent data storage     |
| **JWT**        | Authentication              |
| **Docker**     | Containerization            |
| **Git/GitHub** | Version control             |

---

# Backend Design

The application separates responsibilities across multiple layers.

### Handler Layer

Responsible for:

* Receiving HTTP requests
* Parsing request data
* Returning HTTP responses

### Service Layer

Responsible for:

* Queue business logic
* Token workflows
* Application rules

### Repository Layer

Responsible for:

* Database operations
* Query execution
* Data persistence

### Database Layer

PostgreSQL stores queues, tokens, and administrator information.

This separation keeps HTTP handling, business logic, and database access independent from each other.

---

# Running Locally

## Prerequisites

Install:

* Go
* PostgreSQL
* Docker
* Git

---

## Clone

```bash
git clone https://github.com/thallapallyhitesh/QLess.git
cd QLess
```

---

## Configure Environment

The application loads configuration for:

```text
Database host
Database port
Database user
Database password
Database name
Database SSL mode
Application port
JWT secret
```

Configure these values using the environment configuration expected by the application.

---

## Database

Create the PostgreSQL database and apply:

```bash
psql <your-database> < db/schema.sql
```

The schema creates the required administrator, queue, and token tables.

---

## Run the Server

```bash
go run ./cmd/server
```

The application starts an HTTP server using the configured application port.

---

# Docker

Build the application image:

```bash
docker build -t qless .
```

Run the container:

```bash
docker run qless
```

Configure the required environment variables when running the container.

---

# Example Queue Lifecycle

```text
                 ┌──────────────┐
                 │ Create Queue │
                 └──────┬───────┘
                        │
                        ▼
                  ┌───────────┐
                  │   OPEN    │
                  └─────┬─────┘
                        │
                        ▼
                Customer Joins
                        │
                        ▼
                 Generate Token
                        │
                        ▼
                    WAITING
                        │
                        ▼
                  Queue Advances
                        │
                        ▼
                   COMPLETED
                        │
                        ▼
                 Next Customer
```

---

# Engineering Decisions

## Why PostgreSQL?

Queue and token data have relationships that benefit from relational constraints.

For example, every token belongs to a queue through a foreign-key relationship.

## Why a Service Layer?

Queue operations contain business rules that should not be embedded directly inside HTTP handlers.

Keeping this logic in the service layer makes the backend easier to maintain and extend.

## Why a Repository Layer?

Database access is isolated from business logic so changes to persistence logic do not require rewriting the application layer.

---

# What This Project Demonstrates

* Go backend development
* REST API design
* Layered backend architecture
* Service-repository pattern
* PostgreSQL schema design
* Relational data modeling
* JWT authentication
* Middleware
* Queue and token state management
* Docker-based development
* Configuration management

---

# Future Improvements

Potential extensions:

* Redis-based queue state
* WebSocket-based real-time queue updates
* Notifications when a customer's turn approaches
* Queue priority support
* Appointment scheduling
* Rate limiting
* Automated tests
* API documentation with OpenAPI/Swagger
* Metrics and monitoring
* CI/CD pipeline

These are future improvements and are **not currently represented as implemented features**.

---

# Project

**GitHub:**
https://github.com/thallapallyhitesh/QLess

### Tech Stack

`Go` · `PostgreSQL` · `REST APIs` · `JWT` · `Docker`

---

## Author

**Hitesh Thallapally**

Backend Developer focused on Go, REST APIs, PostgreSQL, Redis, RabbitMQ, Docker, and backend system design.
