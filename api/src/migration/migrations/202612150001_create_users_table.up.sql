-- Migration: create_users_table
CREATE TABLE users
(
    id              BIGSERIAL    NOT NULL PRIMARY KEY,
    created_at      TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at      TIMESTAMP,

    username        VARCHAR(64)  NOT NULL,
    hashed_password VARCHAR(255) NOT NULL,
    display_name    VARCHAR(255) NOT NULL DEFAULT ''
);

SELECT create_updated_at_trigger('users');

CREATE UNIQUE INDEX users_username_unique
    ON users (username) WHERE deleted_at IS NULL;
