# Docker Compose: per-environment files

Split environments by **file**, not by `profiles`: a neutral base plus thin overlays merged with `-f` keeps each environment's differences small and explicit. The `makefile` skill's `makefile-compose.md` provides the targets that drive these files.

## Contents

- Base: `docker-compose.yml` (neutral)
- Overlays
- Rules

## Base: `docker-compose.yml` (neutral)

The base defines services, images, healthchecks, `depends_on`, and named volumes, but **no host ports, no `container_name`, and no environment-specific routing**: overlays own those, so the base composes into any environment unedited. Config follows the `.env` rule in *Rules*.

```yaml
services:
  api:
    build:
      context: .
      dockerfile: ${DOCKERFILE:-Dockerfile}
    # Explicit, interpolated from the auto-loaded ./.env. No env_file: directive.
    environment:
      APP_DB_DSN: postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@db:5432/${POSTGRES_DB}?sslmode=disable
      APP_JWT_SECRET: ${JWT_SECRET}
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "wget", "-q", "--spider", "http://localhost:8080/healthz"]
      interval: 30s
      timeout: 5s
      retries: 3
      start_period: 10s
    depends_on:
      db:
        condition: service_healthy   # never a bare depends_on

  db:
    image: postgres:17
    environment:
      POSTGRES_USER: ${POSTGRES_USER}
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
      POSTGRES_DB: ${POSTGRES_DB}
    volumes:
      - postgres-data:/var/lib/postgresql/data
      - ./config/docker/initdb:/docker-entrypoint-initdb.d:ro   # runs once on empty data dir
    restart: unless-stopped
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${POSTGRES_USER} -d ${POSTGRES_DB}"]
      interval: 5s
      timeout: 3s
      retries: 10

volumes:
  postgres-data:
```

## Overlays

Merge with `docker compose -f docker-compose.yml -f docker-compose.<env>.yml ...`; put the invocation in a header comment of each overlay.

**`docker-compose.local.yml`**: publish ports (configurable, default sane), dev env:
```yaml
services:
  api:
    container_name: app-api
    # Configurable host port with a default: never hardcode. Lets a second
    # stack or a host process coexist without editing the file.
    ports: ["${API_PORT:-8080}:8080"]
    environment:
      GO_ENV: development
  db:
    container_name: app-db
    # Bind to loopback and offset from 5432 (the skill's standard datastore
    # mapping is 25432:5432) to avoid clashing with another project's Postgres.
    ports: ["127.0.0.1:${DB_PORT:-25432}:5432"]
```

**`docker-compose.prod.yml`**: route through the host's **preconfigured** reverse proxy (see *Rules*). The image is built locally from the Dockerfile (no registry in the deploy path unless you want one).

```yaml
services:
  api:
    container_name: app-api
    # Secrets come from the auto-loaded .env (mode 0600, next to the compose
    # files) via the base's environment: map. No env_file: directive.
    restart: always
    networks:
      - default               # reach db on the compose network
      - proxy                 # be reachable by the host Traefik
    labels:
      - traefik.enable=true
      # Two routers to one service: a canonical www router (priority 1) and a
      # bare-apex router, both pointing at the same service. Prefer this over a
      # single Host(`a`) || Host(`www.a`) rule: splitting the hostnames lets you
      # later attach a redirect or per-host middleware (an apex->www 301, a
      # per-host rate limit) to just one of them without re-splitting the rule.
      # APEX_DOMAIN comes from .env (document it in env.sample).
      - traefik.http.routers.app.service=app
      - traefik.http.routers.app.rule=Host(`www.${APEX_DOMAIN}`)
      - traefik.http.routers.app.entrypoints=websecure
      - traefik.http.routers.app.tls.certresolver=le
      - traefik.http.routers.app.priority=1
      - traefik.http.routers.app-bare.service=app
      - traefik.http.routers.app-bare.rule=Host(`${APEX_DOMAIN}`)
      - traefik.http.routers.app-bare.entrypoints=websecure
      - traefik.http.routers.app-bare.tls.certresolver=le
      - traefik.http.services.app.loadbalancer.server.port=8080
      # REQUIRED when the service is on >1 network: pin which one Traefik routes
      # over, or it guesses and routing breaks intermittently after a redeploy.
      - traefik.docker.network=proxy
      # Optional per-route middleware, e.g. a per-IP rate limit on login:
      # - traefik.http.middlewares.app-login.ratelimit.average=5
      # - traefik.http.routers.app-login.rule=Host(`www.${APEX_DOMAIN}`) && Path(`/api/v1/login`)
      # - traefik.http.routers.app-login.middlewares=app-login
    # No published host ports: the app is reachable only through Traefik.
  db:
    container_name: app-db
    restart: always           # no published ports: reachable only on the compose network

networks:
  proxy:
    external: true            # created and watched by the host Traefik, not this stack
```

**`docker-compose.test.yml`**: isolated, disposable, namespaced with `-p`. Run it with `--env-file .env.test` (see `makefile-compose.md` and the `.env` rule):
```yaml
services:
  api:
    ports: ["3001:8080"]
    restart: "no"
  db:
    ports: ["5433:5432"]
    restart: "no"
    volumes:
      # Seeded fixtures instead of the local init scripts.
      - ./config/docker/initdb-test:/docker-entrypoint-initdb.d:ro
```
Its own project name namespaces its network and volumes so it runs alongside local: `docker compose -p app-test -f docker-compose.yml -f docker-compose.test.yml up -d`.

Its literal ports are the one deliberate exception to `${VAR:-default}`: the disposable test stack must not collide with local, so `compose.ports_configurable` excludes `docker-compose.test.yml`.

## Rules

- **Healthcheck on every service.** App: HTTP spider, `interval 30s`. Datastores: native probe (`pg_isready`, `wget /ping`), tight `interval 5s`, `retries 5-10`.
- **`depends_on: { <svc>: { condition: service_healthy } }`**: never a bare `depends_on`, which only waits for container start, not readiness.
- **Address services by compose service name** (`db:5432`), not host ports: those are for humans outside; containers talk over the network.
- **Named volumes** for data; **read-only** bind mount for init scripts (`:ro`), which run once in filename order on an empty data dir.
- **Restart policy per env**: base `unless-stopped`, prod `always`, test `"no"`.
- **`${VAR:-default}`** fallbacks on interpolated vars so a missing value fails loudly or defaults sanely rather than silently emptying a connection string.
- **Configurable host ports, never hardcoded** (see the local block). Every published port is `${SOME_PORT:-<default>}` so a second stack, a host process, or a teammate's machine can override without editing the file; local datastore ports bind to `127.0.0.1`, off the LAN. `compose.ports_configurable` fails a bare `host:container` literal. The DB port bites hardest: hardcoded, a host-run tool (a migration, an `admin create`) reading its DSN from `.env` silently targets the container-internal `5432` and connects to whatever other project holds host `5432`. Keep it one variable, with `env.sample`'s host-facing `DATABASE_URL` on that published `DB_PORT`, not `5432`.
- **Prefer the host's preconfigured reverse proxy over a bundled one.** When the target host runs a shared Traefik (or nginx-proxy) on an external `proxy` network, the prod overlay joins it and routes via labels. Do **not** ship a per-app Traefik binding 80/443: it collides with the host proxy and duplicates TLS. On more than one network, pin `traefik.docker.network=<proxy-net>` (see the prod block).
- **Route apex and www as two routers to one service**, not one combined `Host()` rule: the prod block shows the pattern and why. The apex host is one `.env` variable, canonically **`APEX_DOMAIN`**, consumed by the `Host()` rules. `make up` should refuse to boot prod when it is empty or still the template default: see the `preflight` gate in `makefile-compose.md`.
- **`.env` is the single config source, auto-loaded, no `env_file:` directive.** Compose reads `./.env` (derived by the user from a committed `env.sample`) for `${VAR}` interpolation. Deliver config through an explicit `environment:` map interpolating from it, so each container gets only what it reads; no `env_file:` (it dumps the whole file into the container and duplicates the mechanism). Prod keeps `.env` beside the compose files at mode 0600; the test overlay swaps it via `--env-file .env.test`. `docker compose` reads `.env` but `make` does not: a Makefile guarding on those vars (e.g. `test -n "$$APEX_DOMAIN"`) must `-include .env` and `export` them, or the guard sees an empty value while compose sees the real one. See `makefile-compose.md`.
- **Resource controls where a service can run away** (a gap most compose files miss). Cap file descriptors and, in prod, memory/CPU:
  ```yaml
  services:
    db:
      ulimits:
        nofile: { soft: 262144, hard: 262144 }
      deploy:
        resources:
          limits: { memory: 1g, cpus: "1.0" }
  ```
- **Omit the obsolete top-level `version:` field** (Compose v2 warns on it).
