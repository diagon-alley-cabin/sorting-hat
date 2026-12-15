# sorting-hat

Username/password authentication service for Diagon Alley Cabin apps.
Issues HS256 JWTs that other services (e.g. pensieve) verify with the shared secret.

- `api/` — Go services (adapter / core / rest / migration), same layout as briky-api.
- `ui/`  — reserved.

See `api/README.md` to run it.
