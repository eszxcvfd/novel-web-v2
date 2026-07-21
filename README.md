# Novel Platform

A novel discovery, catalog, and reading platform inspired by Novel Updates.

## Current slice

- Vue, TypeScript, Vite, and shadcn-vue frontend shell.
- Go REST/JSON API using `net/http` and `chi`.
- PostgreSQL schema for the core Novel, Translation, Chapter, Release, Reader, and editorial concepts.
- Read-only catalog endpoint with search and genre filters, surfaced in the frontend shell.
- API health status surfaced in the frontend shell.

## Repository layout

```text
backend/       Go API and PostgreSQL migrations
frontend/      Vue and Vite application
docs/          Domain glossary, architecture decisions, and spec drafts
compose.yaml   Local PostgreSQL service
```

## Product spec preparation

- [Catalog and Reading Vertical Slice](docs/specs/catalog-reading-vertical-slice.md)

## Start PostgreSQL

```bash
docker compose up -d database
psql postgresql://novel:novel_dev@localhost:5432/novel_platform \
  -f backend/migrations/0001_initial.sql
```

## Run the API

```bash
cd backend
go mod download
go test ./...
go run ./cmd/api
```

The API exposes:

- `GET http://localhost:8080/api/v1/health`
- `GET http://localhost:8080/api/v1/novels?search=archivist&genre=fantasy`

The catalog endpoint currently serves demo data; the PostgreSQL migration is ready for the persistence slice.

## Run the frontend

```bash
cd frontend
npm install
npm run dev
```

The Vite development server runs on the port shown in the terminal. The frontend checks the API at `http://localhost:8080` by default; set `VITE_API_URL` when the API is hosted elsewhere.
