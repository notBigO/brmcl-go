# Bengaluru Metro Ticketing Platform

An attempt at replicating Bengaluru's metro ticketing service at a 
much smaller scale.

## Features

- **Ticket booking & cancellation** with BMRC's exact fare slabs (₹10–₹60) and refund policy
- **Train schedules** for Purple and Green lines with station data (56 stations, Kannada names)
- **Wallet system** — prepaid balance deducted on booking, refunded on cancellation
- **RBAC** — `customer`, `station_manager`, `admin` roles with scoped access
- **SOS alerts** — passengers raise emergencies; managers acknowledge and resolve
- **Gate validation** — station managers scan tickets at entry/exit
- **JWT auth** — access + refresh token pair, blacklist on logout, rotation on refresh
- **Redis caching** — stations, schedules, token blacklist
- **Atomic bookings** — single DB transaction for seat decrement + wallet debit + ticket creation
- **Background job** — auto-expires stale tickets every 5 minutes

## Quick Setup

### Prerequisites

- Go 1.21+
- Docker and Docker Compose

### 1. Clone and configure

```bash
git clone https://github.com/notBigO/brmcl-go
cd metro
cp .env.example .env
```

The defaults in `.env.example` work out of the box for local development — no edits needed to get started.

### 2. Start PostgreSQL and Redis

```bash
make docker-up
```

This starts two containers: `metro_postgres` on port `5432` and `metro_redis` on port `6379`. Both have health checks so the seed step won't run until they're ready.

### 3. Seed Bangalore Metro data

```bash
make seed
```

This populates:
- 56 stations across Purple and Green lines (with GPS coords, Kannada names, zones)
- BMRC fare slab rules
- 8 trains (4 per line)
- ~500 sample schedules for today (every 15 min, 6 AM–10 PM)
- An admin user: `admin@bengalurumetro.in` / `Admin@BMRC2024`
- A station manager: `manager.majestic@bengalurumetro.in` / `Manager@BMRC2024`

### 4. Start the server

```bash
make run
```

Server starts at `http://localhost:8080`. Hit `GET /health` to confirm it's up.

---

## Testing with Postman

A full Postman collection is included at:

```
coll.json
```
The collection has:

- **41 requests** across 10 folders covering every endpoint
- **Sample payloads** pre-filled for all POST/PATCH/DELETE requests
- **Auto-save scripts** — login auto-saves `{{token}}`; booking auto-saves `{{ticket_id}}`; station search auto-saves station IDs
- **Collection variables** so requests chain together without manual copy-paste

### Recommended test order (happy path)

1. **Auth → Register Customer** — creates your account, saves token
2. **Auth → Wallet Top-up** — add ₹500
3. **Stations → Get Purple Line Stations** — saves `{{purple_majestic_id}}` and `{{purple_whitefield_id}}`
4. **Schedules → Search Majestic to Whitefield** — saves `{{schedule_id}}`
5. **Tickets → Book Ticket** — deducts wallet, saves `{{ticket_id}}`
6. **SOS → Raise Medical Emergency** — saves `{{sos_id}}`
7. **Auth → Login Station Manager** — saves `{{manager_token}}`
8. **Manager → Gate → Validate Ticket at Entry**
9. **Manager → SOS → Acknowledge → Resolve**
10. **Tickets → Cancel Ticket** — refund applied per BMRC policy

---

## API Summary

| Group | Endpoints |
|---|---|
| Health | `GET /health`, `GET /ready` |
| Auth | Register, Login, Refresh, Logout, Profile, Wallet top-up, Change password |
| Stations | List all, filter by line |
| Schedules | Search by route + date, get by ID |
| Tickets | Book, list mine, get by ID, cancel |
| SOS | Raise alert, my alerts, get by ID |
| Manager – Trains | Add train, list trains |
| Manager – Schedules | Create, update status/delay/platform |
| Manager – Gates | Validate ticket |
| Manager – SOS | Pending alerts, station alerts, acknowledge, resolve |

All authenticated routes require `Authorization: Bearer <token>`. Manager routes additionally require the `station_manager` or `admin` role.
