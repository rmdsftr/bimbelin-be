# Bimbel.in Backend

REST API for an internal tutoring management system. It handles scheduling, attendance, assessments, student learning reports, student invoices, and tutor fee records in one workflow.

## Features

- **Class sessions:** schedules, tutors, students, learning materials, and photo documentation
- **Assessments:** attendance and student scores for each session
- **Student reports:** AI-written summaries of each student's learning progress, based on scores and tutor notes from each session, downloadable as PDF
- **Invoices and tutor fees:** generated from recorded sessions, with payments recorded manually by the owner
- **Email:** automated notifications and teaching reminders sent daily at 20:00 WIB (UTC+7) for the next day's schedule
- **Accounts:** email or Google login, with owner and tutor roles

## Technical Highlights

- **Schedule conflicts:** tutor and student schedules are checked inside database transactions with row-level locking, keeping them safe under concurrent requests.
- **Financial consistency:** row-level locking and unique constraints prevent sessions from being billed twice and recorded payments from exceeding the remaining balance.
- **Data privacy with AI:** student and tutor names are replaced with placeholders before being sent to Gemini, then restored when the response is received.
- **Streaming:** report text is streamed to the frontend through Server-Sent Events.
- **Email queue:** emails are sent in the background using goroutines and channels, with retries, idempotency keys, and graceful shutdown.
- **Security:** JWT in HttpOnly cookies, one active session per account, role-based access control, and Redis rate limiting with an in-memory fallback.

## Tech Stack

| Purpose | Technology |
| --- | --- |
| Language and HTTP | Go, `net/http` |
| Database | PostgreSQL, pgx, sqlc, goose |
| Rate limiting | Redis |
| File storage | Cloudflare R2 |
| AI | Gemini API |
| Email | Resend |
| Deployment | Docker Compose, Cloudflare Tunnel |

## Architecture

A modular monolith organized by business domain. Each request goes through the following flow:

```
router → middleware → handler → service → repository → PostgreSQL
```

- **handler** reads requests and writes responses
- **service** contains validation and business rules
- **repository** handles queries and database transactions

```
cmd/            application entry points
db/
  migrations/   database schema
  queries/      SQL queries for sqlc
internal/
  helpers/      helper functions
  modules/      modules by business domain
  platform/     config, database, middleware, and HTTP utilities
  router/       endpoints and access control
  sources/      Gemini, Resend, Google, and R2 integrations
```