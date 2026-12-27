# Doodle Duel

## Backend

#### Tech Stack
- sqlc:
    Used for database schema generation
    Link:(https://github.com/sqlc-dev/sqlc)
- goose:
    Used for database migration
    Link: (https://github.com/pressly/goose)
- air:
    Used for live-reloading
    Link: (https://github.com/air-verse/air)

#### Useful Commands
- To generate secret
`openssl rand -base64 32`

- To convert base64URL
`echo -n "SECRET" | tr '+' '-' | tr '/' '_' | tr -d '='`