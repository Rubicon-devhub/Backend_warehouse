# Authentication integration

Added endpoints:

- `POST /register` — JSON body: `{"email":"user@example.com","password":"at-least-8-chars"}`
- `POST /login` — same JSON body; returns `{"token":"..."}`
- `GET /profile` — requires `Authorization: Bearer <token>`
- `POST /invoice` — now requires the same Bearer token.

`GET /metrics` remains public.

## Environment

Add `JWT_SECRET` to `.env`. Use a unique random value of at least 32 characters.
Do not commit `.env` or real secrets. `.env.example` contains only a placeholder.

The auth service uses the existing `users` table and stores bcrypt password hashes
in the existing `password_hash` column.

## Important

This is an integration draft based on the uploaded project snapshot. It has not
been run against your PostgreSQL database or built with the project's declared
Go toolchain in this environment. Verify it locally before pushing.
