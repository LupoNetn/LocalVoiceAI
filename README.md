# LocalVoiceAI

AI voice assistant that helps small businesses respond to customer voice or text queries in multiple languages.

> **Status: early scaffold.** The landing page and dashboard screens exist, and the Express backend exposes the planned route structure — but the API routes currently return placeholder responses, the database schema is commented out, and no AI/voice processing is wired up yet. The product vision is documented in [public/docs/PRD.md](public/docs/PRD.md) and [public/docs/Documentation.md](public/docs/Documentation.md).

## Overview

LocalVoiceAI is aimed at small businesses (barbershops, tailors, food vendors, repair shops) whose customers often send voice notes or informal text in languages such as English, Pidgin, or Yoruba. The planned product transcribes voice messages, generates a reply using the business's own context (services, pricing, opening hours), and lets the owner manage conversations from a web dashboard.

What is built so far is the shell of that product: a Next.js frontend with a marketing landing page and dashboard sections, and an Express server with route modules for auth, assistant, business, conversations, and analytics.

## What exists today

**Frontend (Next.js, App Router)**

- Landing page (`app/page.js`) — hero, features, how-it-works, pricing sections
- Dashboard pages: `dashboard`, `assistant`, `conversations`, `analytics`, `business`, `languages`, `settings`, plus `login` and `register` — currently static screens with form placeholders, not connected to the API
- Shared layout components: `Sidebar`, `Header`, `DashboardLayout`
- Tailwind CSS 4 styling

**Backend (Express, `server/`)**

- Route modules mounted under `/api/auth`, `/api/assistant`, `/api/business`, `/api/conversations`, `/api/analytics` — each handler currently returns a placeholder JSON message (the assistant query endpoint returns a canned greeting)
- CORS + JSON body parsing; `pg` and `dotenv` are dependencies but no database connection is made yet
- `server/db/schema.sql` — the planned PostgreSQL schema (users, businesses, conversations, message_logs, analytics_summary), fully commented out as a placeholder

**Docs**

- [public/docs/PRD.md](public/docs/PRD.md) — product requirements: problem, target users, core features
- [public/docs/Documentation.md](public/docs/Documentation.md) — planned architecture, pages, API, and team task assignment
- [public/docs/UI.md](public/docs/UI.md) — UI notes

## Planned architecture

Per the project docs, the target system is:

```mermaid
flowchart LR
    Customer[Customer<br/>voice / text] --> Assistant[Assistant API]
    Owner[Business owner] --> Web[Next.js dashboard]
    Web --> API[Express REST API]
    Assistant --> API
    API --> AI[AI layer<br/>speech-to-text + LLM reply]
    API --> PG[(PostgreSQL<br/>users, businesses,<br/>conversations, logs)]
```

Today, the dashboard and API exist as scaffolds and the AI layer and database are not yet connected.

## Tech stack

- **Frontend:** Next.js 16.1.6, React 19.2.3, Tailwind CSS 4 (root `package.json`)
- **Backend:** Node.js, Express 4, `pg`, `cors`, `dotenv`; nodemon for development (`server/package.json`)
- **Planned:** PostgreSQL; an LLM API for response generation (per docs)

## Project structure

```text
app/                  Next.js pages (landing, dashboard sections, auth)
components/layout/    Sidebar, Header, DashboardLayout
public/docs/          PRD, technical documentation, UI notes
server/
  index.js            Express entrypoint, mounts /api/* routes
  routes/             auth, assistant, business, conversations, analytics (placeholders)
  db/schema.sql       planned schema (commented out)
```

## Getting started

Frontend:

```bash
npm install
npm run dev     # next dev
```

Other root scripts: `npm run build`, `npm start`, `npm run lint`.

Backend (separate package):

```bash
cd server
npm install
npm run dev     # nodemon index.js
```

`npm start` runs `node index.js`. The server listens on `PORT` (default 5000).

### Environment variables

| Name | Used by | Purpose |
|---|---|---|
| `PORT` | server | HTTP port (default 5000) |

No other environment variables are read by the current code.

## API (current placeholder routes)

| Method | Path | Current behaviour |
|---|---|---|
| `GET` | `/` | `{ message: "LocalVoice AI backend is running" }` |
| `POST` | `/api/auth/register` | Placeholder message |
| `POST` | `/api/auth/login` | Placeholder message |
| `GET` | `/api/assistant/` | Placeholder message |
| `POST` | `/api/assistant/query` | Canned greeting reply |
| `GET` / `PUT` | `/api/business/profile` | Placeholder messages |
| `GET` | `/api/conversations/` | Placeholder message |
| `GET` | `/api/conversations/:id` | Placeholder message |
| `GET` | `/api/analytics/stats` | Placeholder message |

## Limitations / next steps

- No real authentication, database access, voice transcription, or AI responses yet — handlers return placeholders and the schema is commented out
- Frontend pages are static and do not call the backend; login/register are stub screens
- Duplicate `app/layout.js`/`app/layout.jsx` should be consolidated
- No tests in either package
