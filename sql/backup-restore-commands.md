# PostgreSQL backup and restore commands

Run these commands in PowerShell from the repository's `sql` folder. They use the running Docker container named `my-postgres`.

Create a custom-format backup inside the container and copy it to this folder:

```powershell
docker exec my-postgres pg_dump -U postgres -d practice_db -Fc -f /tmp/practice_db.backup
docker cp my-postgres:/tmp/practice_db.backup .\practice_db.backup
```

Restore the backup to a separate database:

```powershell
docker exec my-postgres createdb -U postgres practice_restore
docker exec my-postgres pg_restore -U postgres -d practice_restore /tmp/practice_db.backup
docker exec my-postgres psql -U postgres -d practice_restore -c "SELECT count(*) FROM practice.customers;"
```

The restored database is `practice_restore`. The backup file is `practice_db.backup`.
