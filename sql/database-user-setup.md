# PostgreSQL database and application role notes

The practice database is `practice_db`. Its sample tables are in the `practice` schema.

The application role is `training_app`. It is a login role, not a superuser. It has connection access to `practice_db`, usage access to the `practice` schema, and CRUD permissions on the sample tables used by the application.

Set the role password with psql locally. Keep the password in the `DB_PASSWORD` environment variable; do not place it in Go source or commit it.

Application connection variables:

- `DB_HOST=localhost`
- `DB_PORT=5432`
- `DB_USER=training_app`
- `DB_NAME=practice_db`
- `DB_PASSWORD` is set locally
