# Appointment Booking API

A production-oriented appointment scheduling REST API built with **Go (Golang), Echo, PostgreSQL, GORM, Redis, JWT, and Docker**.

The system enables customers to discover service providers, check real-time availability, book appointments, reschedule or cancel reservations, and receive automated notifications. Service providers can manage their services, working hours, unavailable periods, and appointment schedules through a centralized backend platform.

Designed with modular architecture, database-level concurrency protection, and scalable background job processing.

---

## Table of Contents

- [Overview](#overview)
- [Key Features](#key-features)
- [Technology Stack](#technology-stack)
- [System Architecture](#system-architecture)
- [User Roles](#user-roles)
- [Project Structure](#project-structure)
- [Database Design](#database-design)
- [Appointment Lifecycle](#appointment-lifecycle)
- [API Documentation](#api-documentation)
- [Getting Started](#getting-started)
- [Environment Variables](#environment-variables)
- [Running with Docker](#running-with-docker)
- [Testing](#testing)
- [Security](#security)
- [Development Roadmap](#development-roadmap)
- [Future Enhancements](#future-enhancements)
- [Contributing](#contributing)
- [License](#license)

---

## Overview

Appointment Booking API is a backend platform designed to simplify scheduling and appointment management for businesses and independent service providers.

It provides a centralized scheduling engine where customers can discover providers, explore services, check available time slots, and reserve appointments.

The system handles complex scheduling requirements, including provider working hours, service durations, break periods, holidays, timezone differences, and overlapping booking prevention.

### Primary Use Cases

- **Healthcare:** Doctor consultations, clinic appointments, and patient scheduling.
- **Beauty & Wellness:** Salon bookings, spa reservations, and therapy sessions.
- **Professional Services:** Consultant meetings, coaching sessions, and freelance appointments.
- **Business Services:** Customer consultations and service reservations.

### Project Goals

- Build a reliable appointment scheduling backend.
- Prevent double bookings under concurrent requests.
- Implement dynamic availability calculations.
- Support multiple service providers.
- Provide secure authentication and role-based authorization.
- Automate appointment reminders and notifications.
- Maintain clean, modular, and testable backend architecture.

---

## Key Features

### Authentication & Authorization

- User registration and login.
- JWT access and refresh tokens.
- Secure password hashing.
- Refresh token rotation.
- Email verification.
- Password recovery and reset.
- Role-based access control (RBAC).
- Account activation and deactivation.

### Provider Management

- Provider registration and profile management.
- Provider verification and approval.
- Service provider discovery.
- Provider search and filtering.
- Provider-specific service management.
- Working hours and availability configuration.

### Service Management

- Create, update, and deactivate services.
- Configure appointment duration.
- Set service pricing and currency.
- Configure buffer time between appointments.
- Manage provider-specific services.
- Service search and filtering.

### Availability Management

- Weekly working hours.
- Multiple working periods per day.
- Break time configuration.
- Holidays and special availability.
- Temporary blocked time slots.
- Provider timezone support.
- Dynamic available slot generation.
- Advance booking restrictions.

### Appointment Management

- Real-time available slot checking.
- Appointment booking.
- Unique booking reference generation.
- Appointment confirmation and rejection.
- Appointment cancellation.
- Appointment rescheduling.
- Appointment status tracking.
- Booking history.
- Concurrent booking protection.
- Transaction-safe booking operations.

### Notification & Reminder System

- Booking confirmation notifications.
- Appointment cancellation notifications.
- Rescheduling notifications.
- Automated appointment reminders.
- Background job processing.
- Failed notification retry handling.
- Duplicate notification prevention.

### Reviews & Analytics

- Customer reviews and ratings.
- Provider rating calculation.
- Appointment statistics.
- Provider dashboard metrics.
- Administrative reports.
- Booking activity monitoring.

---

## Technology Stack

| Category             | Technology              |
| -------------------- | ----------------------- |
| Programming Language | Go                      |
| HTTP Framework       | Echo                    |
| Database             | PostgreSQL              |
| ORM                  | GORM                    |
| Cache                | Redis                   |
| Authentication       | JWT                     |
| Authorization        | RBAC                    |
| Validation           | go-playground/validator |
| Background Jobs      | Asynq                   |
| Logging              | Uber Zap                |
| Configuration        | Viper                   |
| API Documentation    | Swagger / OpenAPI       |
| Database Migration   | golang-migrate          |
| Containerization     | Docker                  |
| Orchestration        | Docker Compose          |
| Testing              | Go Testing, Testify     |
| CI/CD                | GitHub Actions          |

---

## System Architecture

The application follows a modular layered architecture inspired by Clean Architecture principles.

```text
                    CLIENT APPLICATIONS
                 Web App | Mobile App | Admin
                           |
                           v
                    ECHO HTTP SERVER
                           |
                  ROUTES & MIDDLEWARE
                           |
             Authentication | Validation | RBAC
                           |
                           v
                  BUSINESS LOGIC LAYER
                           |
       +-------------------+-------------------+
       |          |        |        |           |
      Auth      User    Provider  Booking   Availability
       |          |        |        |           |
       +-------------------+-------------------+
                           |
                           v
                    REPOSITORY LAYER
                           |
                 GORM / DATABASE QUERIES
                           |
              +------------+------------+
              |                         |
              v                         v
         PostgreSQL                   Redis
         Persistent Data          Cache / Queue
                                        |
                                        v
                                ASYNQ WORKERS
                                        |
                              Email & Reminders
```

### Architecture Principles

- Separation of concerns.
- Dependency injection.
- Repository pattern.
- Service-layer business logic.
- Centralized error handling.
- Reusable middleware.
- Transaction-based database operations.
- Testable business logic.

---

## User Roles

The platform supports three primary roles.

| Role     | Responsibilities                                                                |
| -------- | ------------------------------------------------------------------------------- |
| Customer | Discover providers, book appointments, manage reservations, and submit reviews. |
| Provider | Manage services, configure availability, and manage appointments.               |
| Admin    | Manage users, approve providers, monitor appointments, and access analytics.    |

### Customer Permissions

- Manage personal profile.
- Browse providers and services.
- View available appointment slots.
- Create and manage bookings.
- Cancel or reschedule appointments.
- View booking history.
- Submit reviews for completed appointments.

### Provider Permissions

- Manage provider profile.
- Create and manage services.
- Configure working hours.
- Manage breaks and blocked periods.
- View upcoming appointments.
- Confirm or reject bookings.
- Complete appointments.

### Admin Permissions

- Manage users and providers.
- Approve or suspend providers.
- Manage platform appointments.
- Monitor system activities.
- Access administrative analytics.

---

## Project Structure

```text
appointment-booking-api/
│
├── cmd/
│   └── api/
│       └── main.go
│
├── config/
│   └── config.go
│
├── internal/
│   ├── auth/
│   ├── user/
│   ├── provider/
│   ├── service/
│   ├── availability/
│   ├── appointment/
│   ├── notification/
│   ├── review/
│   ├── admin/
│   └── dashboard/
│
├── pkg/
│   ├── database/
│   ├── redis/
│   ├── middleware/
│   ├── validator/
│   ├── logger/
│   ├── response/
│   ├── errors/
│   └── utils/
│
├── migrations/
│
├── docs/
│   └── swagger/
│
├── tests/
│   ├── integration/
│   └── fixtures/
│
├── deployments/
│   ├── Dockerfile
│   └── docker-compose.yml
│
├── scripts/
│
├── .github/
│   └── workflows/
│       └── ci.yml
│
├── .env.example
├── .gitignore
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

---

## Database Design

The application uses PostgreSQL as its primary relational database.

### Core Database Tables

| Table                      | Description                                          |
| -------------------------- | ---------------------------------------------------- |
| users                      | Stores user accounts and authentication information. |
| roles                      | Defines platform roles.                              |
| providers                  | Stores service provider profiles.                    |
| services                   | Stores provider service information.                 |
| provider_services          | Maps providers to services.                          |
| working_hours              | Stores weekly provider schedules.                    |
| availability_exceptions    | Stores holidays and special schedules.               |
| blocked_slots              | Stores unavailable time periods.                     |
| appointments               | Stores appointment reservations.                     |
| appointment_status_history | Tracks appointment status changes.                   |
| refresh_tokens             | Manages authentication sessions.                     |
| reviews                    | Stores customer feedback.                            |
| notifications              | Stores notification records.                         |
| notification_jobs          | Tracks scheduled notification jobs.                  |
| audit_logs                 | Records important system activities.                 |

### Database Considerations

- UUID primary keys.
- Foreign key relationships.
- Indexed frequently queried columns.
- Unique booking references.
- UTC timestamp storage.
- Provider timezone configuration.
- Database transactions for booking operations.
- PostgreSQL exclusion constraints for overlapping appointments.

### Double Booking Prevention

Preventing double bookings is a critical requirement.

The application combines availability validation, transactional database operations, and PostgreSQL exclusion constraints.

Example:

```sql
CREATE EXTENSION IF NOT EXISTS btree_gist;

ALTER TABLE appointments
ADD CONSTRAINT prevent_provider_double_booking
EXCLUDE USING gist (
    provider_id WITH =,
    tstzrange(start_time, end_time, '[)') WITH &&
)
WHERE (status IN ('PENDING', 'CONFIRMED'));
```

This constraint prevents overlapping active appointments for the same provider, including concurrent booking requests.

Cancelled and rejected appointments do not occupy the provider's schedule.

---

## Appointment Lifecycle

Appointments follow a controlled state transition workflow.

```text
              PENDING
                  |
          +-------+-------+
          |               |
          v               v
      CONFIRMED        REJECTED
          |
     +----+------+
     |           |
     v           v
  COMPLETED   CANCELLED
```

Additional supported status:

- `NO_SHOW`
- `CANCELLED`
- `REJECTED`

All status transitions are validated through the business logic layer.

Appointment status history is maintained for auditing and tracking purposes.

---

## API Documentation

Base URL:

```text
http://localhost:8080/api/v1
```

### Authentication

| Method | Endpoint                | Description            |
| ------ | ----------------------- | ---------------------- |
| POST   | `/auth/register`        | Register a user        |
| POST   | `/auth/login`           | Authenticate user      |
| POST   | `/auth/refresh`         | Refresh access token   |
| POST   | `/auth/logout`          | Logout                 |
| POST   | `/auth/verify-email`    | Verify email           |
| POST   | `/auth/forgot-password` | Request password reset |
| POST   | `/auth/reset-password`  | Reset password         |
| GET    | `/auth/me`              | Get authenticated user |

### Users

| Method | Endpoint             | Description        |
| ------ | -------------------- | ------------------ |
| GET    | `/users/me`          | Get profile        |
| PATCH  | `/users/me`          | Update profile     |
| PATCH  | `/users/me/password` | Change password    |
| DELETE | `/users/me`          | Deactivate account |

### Providers

| Method | Endpoint                  | Description             |
| ------ | ------------------------- | ----------------------- |
| POST   | `/providers`              | Create provider profile |
| GET    | `/providers`              | List providers          |
| GET    | `/providers/:id`          | Get provider details    |
| PATCH  | `/providers/:id`          | Update provider         |
| GET    | `/providers/:id/services` | List provider services  |
| GET    | `/providers/:id/reviews`  | List provider reviews   |

### Services

| Method | Endpoint                 | Description         |
| ------ | ------------------------ | ------------------- |
| POST   | `/providers/me/services` | Create service      |
| GET    | `/providers/me/services` | List services       |
| GET    | `/services/:id`          | Get service details |
| PATCH  | `/services/:id`          | Update service      |
| DELETE | `/services/:id`          | Deactivate service  |

### Availability

| Method | Endpoint                                | Description                |
| ------ | --------------------------------------- | -------------------------- |
| GET    | `/providers/:id/availability`           | Get provider availability  |
| PUT    | `/providers/me/working-hours`           | Configure working hours    |
| GET    | `/providers/:id/available-slots`        | Get available slots        |
| POST   | `/providers/me/blocked-slots`           | Block time slots           |
| DELETE | `/providers/me/blocked-slots/:id`       | Remove blocked slots       |
| POST   | `/providers/me/availability-exceptions` | Add availability exception |

### Appointments

| Method | Endpoint                       | Description             |
| ------ | ------------------------------ | ----------------------- |
| POST   | `/appointments`                | Create appointment      |
| GET    | `/appointments`                | List appointments       |
| GET    | `/appointments/:id`            | Get appointment details |
| PATCH  | `/appointments/:id/cancel`     | Cancel appointment      |
| PATCH  | `/appointments/:id/reschedule` | Reschedule appointment  |
| PATCH  | `/appointments/:id/confirm`    | Confirm appointment     |
| PATCH  | `/appointments/:id/complete`   | Complete appointment    |
| PATCH  | `/appointments/:id/reject`     | Reject appointment      |
| GET    | `/appointments/:id/history`    | Get appointment history |

### Reviews

| Method | Endpoint                    | Description          |
| ------ | --------------------------- | -------------------- |
| POST   | `/appointments/:id/reviews` | Submit review        |
| GET    | `/providers/:id/reviews`    | Get provider reviews |
| PATCH  | `/reviews/:id`              | Update review        |
| DELETE | `/reviews/:id`              | Delete review        |

### Administration

| Method | Endpoint                       | Description          |
| ------ | ------------------------------ | -------------------- |
| GET    | `/admin/dashboard`             | Dashboard statistics |
| GET    | `/admin/users`                 | List users           |
| PATCH  | `/admin/users/:id/status`      | Manage user status   |
| GET    | `/admin/providers`             | List providers       |
| PATCH  | `/admin/providers/:id/approve` | Approve provider     |
| GET    | `/admin/appointments`          | Manage appointments  |
| GET    | `/admin/reports`               | Platform reports     |

> Note: These endpoints describe the planned API contract. Actual availability depends on the implemented modules.

---

## Getting Started

### Prerequisites

Install the following tools:

- Go 1.23+
- PostgreSQL 15+
- Redis 7+
- Git
- Docker and Docker Compose (optional)

### 1. Clone the Repository

```bash
git clone https://github.com/alive1258/appointment-booking-api.git

cd appointment-booking-api
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Configure Environment Variables

Create your environment file:

```bash
cp .env.example .env
```

Update the database, Redis, JWT, and email configuration.

### 4. Run Database Migrations

```bash
make migrate-up
```

Or use the migration tool directly:

```bash
migrate -path migrations \
  -database "postgres://postgres:password@localhost:5432/appointment_db?sslmode=disable" \
  up
```

### 5. Start the Application

```bash
go run ./cmd/api
```

The API will be available at:

```text
http://localhost:8080
```

---

## Environment Variables

Create a `.env` file using the following configuration.

```env
# Application
APP_NAME=appointment-booking-api
APP_ENV=development
APP_PORT=8080

# PostgreSQL
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=appointment_db
DB_SSLMODE=disable

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=

# JWT
JWT_ACCESS_SECRET=your-access-secret
JWT_REFRESH_SECRET=your-refresh-secret
JWT_ACCESS_EXPIRY=15m
JWT_REFRESH_EXPIRY=168h

# Email
SMTP_HOST=
SMTP_PORT=587
SMTP_USERNAME=
SMTP_PASSWORD=
SMTP_FROM=
```

Never commit production credentials or real secrets to version control.

---

## Running with Docker

Build and start the application infrastructure:

```bash
docker compose -f deployments/docker-compose.yml up --build -d
```

Check running containers:

```bash
docker compose -f deployments/docker-compose.yml ps
```

View application logs:

```bash
docker compose -f deployments/docker-compose.yml logs -f
```

Stop services:

```bash
docker compose -f deployments/docker-compose.yml down
```

---

## Testing

Run all tests:

```bash
go test ./...
```

Run tests with verbose output:

```bash
go test -v ./...
```

Run race detection:

```bash
go test -race ./...
```

Generate coverage:

```bash
go test -coverprofile=coverage.out ./...

go tool cover -html=coverage.out
```

### Important Test Scenarios

- Successful user registration and login.
- Unauthorized access prevention.
- Provider availability calculations.
- Booking outside working hours.
- Double booking prevention.
- Concurrent appointment requests.
- Appointment cancellation.
- Appointment rescheduling.
- Invalid appointment state transitions.
- Reminder scheduling and retry handling.
- Duplicate notification prevention.

---

## Security

Security is a fundamental part of the application.

Implemented or planned security measures include:

- Secure password hashing.
- JWT-based authentication.
- Refresh token rotation.
- Role-based access control.
- Input validation.
- Rate limiting.
- CORS configuration.
- Secure HTTP headers.
- SQL injection protection.
- Resource ownership validation.
- Environment-based secrets.
- Audit logging.

---

## Development Roadmap

The project is organized into the following development phases.

- [ ] Project initialization and infrastructure.
- [ ] Database schema and migrations.
- [ ] Authentication and authorization.
- [ ] User and provider management.
- [ ] Service management.
- [ ] Availability and scheduling engine.
- [ ] Appointment booking engine.
- [ ] Concurrency and double booking prevention.
- [ ] Notifications and background jobs.
- [ ] Reviews and ratings.
- [ ] Administrative dashboard and analytics.
- [ ] Unit and integration testing.
- [ ] Swagger documentation.
- [ ] Docker and CI/CD.
- [ ] Production deployment.

---

## Future Enhancements

Potential extensions for evolving the platform into a complete scheduling SaaS product:

- Recurring appointments.
- Multi-provider organizations.
- Multi-location management.
- Online payment integration.
- Refund and payment management.
- Appointment waitlists.
- Google Calendar synchronization.
- Real-time notifications using WebSockets.
- Subscription and billing management.
- AI-powered scheduling assistant.
- Automated provider recommendations.
- Multi-tenant architecture.

---

## Contributing

Contributions, suggestions, and improvements are welcome.

1. Fork the repository.
2. Create a feature branch.
3. Implement your changes.
4. Add relevant tests.
5. Commit your changes with meaningful commit messages.
6. Submit a pull request.

Example:

```bash
git checkout -b feat/appointment-rescheduling

git add .

git commit -m "feat: implement appointment rescheduling workflow"

git push origin feat/appointment-rescheduling
```

---

## License

This project is licensed under the MIT License.

See the [LICENSE](LICENSE) file for details.

---

## Author

**Zamirul Kabir Sajib**

Software Engineer | Backend Development | Go | Node.js | PostgreSQL

- GitHub: [@alive1258](https://github.com/alive1258)
- LinkedIn: [Zamirul Kabir](https://linkedin.com/in/zamirul-kabir-575a41279/)
- Portfolio: [Personal Portfolio](https://alive1258.github.io/portfolio-zamirul-kabir)

---

**Built with Go, PostgreSQL, and a focus on reliable backend engineering.**
