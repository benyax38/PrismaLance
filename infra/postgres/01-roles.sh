#!/bin/sh
# Se ejecuta solo la primera vez que se crea el volumen de PostgreSQL.
# Crea el rol de la aplicación: sin superusuario y sin BYPASSRLS, para que RLS siempre aplique.
set -eu
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<SQL
CREATE ROLE tendersecure_app LOGIN PASSWORD '${APP_DB_PASSWORD}' NOSUPERUSER NOBYPASSRLS;
GRANT CONNECT ON DATABASE ${POSTGRES_DB} TO tendersecure_app;
SQL
