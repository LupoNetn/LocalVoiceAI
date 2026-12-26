# Voxy

Voxy is an always-online AI employee for businesses. Version 1 manages inventory and availability, tends to orders, and collects payment.

## Repository structure

```text
frontend/   Next.js frontend
backend/    Golang backend
```

## Frontend

```bash
cd frontend
npm install
npm run dev
```

## Backend

```bash
cd backend
go run ./cmd/api
```

See [`backend/README.md`](backend/README.md) for the module-by-module backend plan and [`backend/api/README.md`](backend/api/README.md) for the API documentation.

## Status

The frontend and Golang backend are not wired together yet. The backend currently exposes a health-check server while the modules are built out.
