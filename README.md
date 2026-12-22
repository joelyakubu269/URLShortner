# URL Shortener

A URL shortener built with Go and MySQL, with a simple web page for creating and managing short links.

**Live demo:** https://urlshortner-production-b9217ea1.up.railway.app

## Features

- Create short links for `http` and `https` URLs
- Redirect short links to the original URL
- Retrieve, update and delete links
- Count visits to each short link

## Tech stack

Go (`net/http`), MySQL, SQLC, HTML/CSS/JavaScript, Railway

## API

POST requests take form-encoded fields.

| Method | Route | Input | Success |
|---|---|---|---|
| POST | `/shorten` | `url` | `201` with the new link |
| GET | `/r/{code}` | code in the path | `302` redirect |
| GET | `/retrieve` | `code` query parameter | `200` with link details |
| POST | `/update` | `code`, `url` | `200` with the updated link |
| POST | `/delete` | `code` | `204` |

Unknown short codes return `404`. An invalid URL sent to `/shorten` returns `400`.

Example:

```bash
curl -X POST https://urlshortner-production-b9217ea1.up.railway.app/shorten \
  -d "url=https://en.wikipedia.org/wiki/URL_shortening"
```

Response fields: `id`, `url`, `shortCode`, `createdAt`, `updatedAt`, and `accessCount` (left out when zero).

## Running locally

You need Go and access to a MySQL database.

1. Create the table using `scissors/backend/db/schema.sql`.
2. From the `scissors` folder, set the database variables:

```bash
export DB_HOST=your-host
export DB_PORT=3306
export DB_USER=your-user
export DB_NAME=your-database
read -s -p "DB password: " DB_PASSWORD; export DB_PASSWORD; echo
```

3. Build and run:

```bash
go build -o app ./backend
./app
```

4. Open http://localhost:8080. Set `PORT` to use a different port.

Run the app from the `scissors` folder, because it serves the `frontend` folder by relative path.

## Deployment (Railway)

- Root directory: `/scissors`
- Build command: `go build -o app ./backend`
- Start command: `./app`
- Variables: `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, referencing the MySQL service's private values

## Known limitations

- There is no authentication: anyone who knows a short code can view, update or delete that link.
- Shortening the same URL again creates a new short code.
