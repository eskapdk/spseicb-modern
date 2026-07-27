-- Creates one database per service (constitution §5.1: database-per-service).
-- Postgres runs every file in /docker-entrypoint-initdb.d once, on first boot
-- of an empty data volume.

CREATE DATABASE spseicb_auth;

\connect spseicb_auth
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
