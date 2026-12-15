# sorting-hat API

### Modules
- `src/adapter`   — gorm models and repositories
- `src/core`      — entities, use cases, constants, properties
- `src/rest`      — gin REST service (golib + fx)
- `src/migration` — SQL migrations (golib-migrate) and the `create-user` CLI

### Run locally
Each runnable module reads `config/default.yml` plus the profile in `APP_PROFILES`
(default `local-production` → `config/local-production.yml`). `config/local*.yml` files are
git-ignored: fill in the empty `password` / `secret` values yourself.

```shell
make tidy
make migrate                 # APP_PROFILES=local-production by default
make create-user USERNAME=me # prompts for the password
make rest                    # listens on app.port (6874 in local-production)
```

### Endpoints
| Method | Path                 | Body (multipart form)      | Auth   |
|--------|----------------------|----------------------------|--------|
| POST   | /api/v1/auth/sign-in | `username`, `password`     | –      |
| POST   | /api/v1/auth/refresh | `refreshToken`             | –      |
| GET    | /api/v1/users/me     | –                          | Bearer |
| GET    | /actuator/health     | –                          | –      |

### JWT
HS256 signed with `app.jwt.secret`. Claims: `userId`, `username`, `tokenType`
(`access` | `refresh`), `iss = "Diagon Alley Cabin"`, `sub = "Sorting Hat"`.
Other services verify access tokens with the same secret and must reject `tokenType != access`.
