# Seroom

Seroom is a room booking and scheduling application with a Go Fiber frontend, a Go Fiber API, and PostgreSQL.

## Run frontend and backend with Docker

PostgreSQL stays on the host machine; the Docker services connect to it through `host.docker.internal`.

1. Make sure PostgreSQL is running and `seroom-be/app/.env` has the database name, user, password, `ADMIN_USERNAME`, `ADMIN_PASSWORD`, and a stable `TOKEN_SECRET` (at least 32 characters). Apply `seroom-be/database/schema.sql` to that database if you have not already.
2. From the repository root, build and start both application containers:

   ```powershell
   docker compose up --build -d
   ```

3. Check that the API is ready and open the frontend:

   ```powershell
   Invoke-RestMethod http://localhost:3013/readyz
   ```

   Open `http://localhost:5010` in a browser.

The API container loads the backend settings from `seroom-be/app/.env`; Compose overrides `DB_HOST` to `host.docker.internal`. The frontend container talks to the API over the Compose network at `http://seroom-be:3013`. The `.env` files are not baked into either image.

To see logs or stop the services:

```powershell
docker compose logs -f
docker compose down
```

For native development without Docker, run `go run .` from each service folder instead.

## Main API routes

- `POST /auth/login`, `GET /auth/me`
- `/users` for Admin user management
- `/master/program-studi`, `/master/jenis-kegiatan`, `/master/ruang`
- `/jadwal` for viewing, booking, and cancellation
- `/dashboard/ruangan-hari-ini` and `/dashboard/ruangan-live`

Database migrations are manual; update `seroom-be/database/schema.sql` when changing the schema.

The overlap trigger follows the provided `COUNT(*)` design; simultaneous bookings can still race. Discuss adding a PostgreSQL `EXCLUDE` constraint with `btree_gist` before relying on strict concurrent booking guarantees. Changing a room to Maintenance does not automatically cancel its existing bookings.
