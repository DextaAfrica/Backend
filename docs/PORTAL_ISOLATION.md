# Separate Ops and Admin Backend Instances

The Go API is stateless apart from its database and can serve either portal. Run two independent Compose projects; do not point both hostnames at one API deployment. Each project gets its own PostgreSQL and Redis volumes, database, JWT secret, bootstrap account, CORS origin, frontend revalidation secret, storage configuration, and webhook credentials.

Prepare separate environment files from `.env.example`, setting `PORTAL_MODE=ops` in `.env.ops` and `PORTAL_MODE=admin` in `.env.admin`. Use unique values for every credential and use each portal's own `BACKEND_SERVICE_MODULES` grant list. Start them as separate projects:

```sh
docker compose --env-file .env.ops -p dexta-ops up -d --build
docker compose --env-file .env.admin -p dexta-admin up -d --build
```

Set different `API_HOST_PORT` values when both projects run on one host, then route each hostname only to its matching API. The Admin-portal frontend also binds its signed service token to `PORTAL_MODE`; the Go API rejects a token minted for the other portal. HR routes require the HR module and department claim for user tokens. The trusted portal service identity receives only its configured module grants.

This does not migrate records from an older shared database. Review and migrate records to the appropriate portal database before changing production traffic; retain a protected backup until the cutover is verified.
