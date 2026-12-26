# Voxy

Voxy is an always-online AI employee for businesses. Version 1 manages inventory and availability, tends to orders, and collects payment.

## Repository structure

```text
frontend/   Next.js frontend
backend/    Golang backend
docs/       Product and legacy documentation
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

See [`backend/README.md`](backend/README.md) for the module-by-module backend plan.

## Status

The frontend and Golang backend are not wired together yet. The backend currently exposes a health-check server while the modules are built out.
