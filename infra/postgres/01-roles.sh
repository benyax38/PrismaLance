#!/bin/sh

# Se ejecuta solo la primera vez que se crea el volumen de PostgreSQL.
# Crea el rol de la aplicación: sin superusuario y sin BYPASSRLS, para que RLS siempre aplique.

set -eu

psql \
  -v ON_ERROR_STOP=1 \
  -v app_db_password="$APP_DB_PASSWORD" \
  -v db_name="$POSTGRES_DB" \
  --username "$POSTGRES_USER" \
  --dbname "$POSTGRES_DB" <<SQL
CREATE ROLE tendersecure_app
  LOGIN
  PASSWORD :'app_db_password'
  NOSUPERUSER
  NOBYPASSRLS;

GRANT CONNECT ON DATABASE :"db_name" TO tendersecure_app;
SQL
