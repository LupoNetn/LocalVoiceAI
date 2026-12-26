# Voxy

Voxy is an always-online AI employee for businesses.

It helps a business tend to online customers while the owner and staff focus on physical customers. For version 1, Voxy manages inventory and availability, tends to orders, and collects payment before notifying the business to fulfil.

## What Voxy does

- Answers customer messages online.
- Shows what is currently available.
- Builds the customer's order.
- Confirms the order and total with the customer.
- Sends a payment link and collects payment.
- Notifies the business after payment is confirmed.
- Escalates to a human when it is unsure or the customer needs help.

## Repository structure

```text
frontend/   Next.js frontend
backend/    Golang backend
docs/       Project documentation
```

## Running locally

Frontend:

```bash
cd frontend
npm install
npm run dev
```

Backend:

```bash
cd backend
go run ./cmd/api
```

## Status

The frontend and Golang backend are not wired together yet. The backend currently exposes a health-check server while the modules are built out.
