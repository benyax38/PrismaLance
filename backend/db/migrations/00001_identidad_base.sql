-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;
GRANT USAGE ON SCHEMA public TO tendersecure_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO tendersecure_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO tendersecure_app;
CREATE TABLE empresas (id uuid PRIMARY KEY DEFAULT gen_random_uuid(), rut text NOT NULL UNIQUE, razon_social text NOT NULL, correo_contacto text NOT NULL, es_mandante boolean NOT NULL DEFAULT false, activa boolean NOT NULL DEFAULT true, creado_en timestamptz NOT NULL DEFAULT now());
CREATE TABLE usuarios (id uuid PRIMARY KEY DEFAULT gen_random_uuid(), correo text NOT NULL UNIQUE, password_hash text NOT NULL, nombre_completo text NOT NULL, es_admin_plataforma boolean NOT NULL DEFAULT false, activo boolean NOT NULL DEFAULT true, creado_en timestamptz NOT NULL DEFAULT now());
CREATE TABLE miembros_empresa (id uuid PRIMARY KEY DEFAULT gen_random_uuid(), empresa_id uuid NOT NULL REFERENCES empresas(id) ON DELETE RESTRICT, usuario_id uuid NOT NULL UNIQUE REFERENCES usuarios(id) ON DELETE RESTRICT, rol text NOT NULL CHECK (rol IN ('ADMIN','GESTOR','REVISOR','AUDITOR','PROVEEDOR')), cargo text NOT NULL DEFAULT '', activo boolean NOT NULL DEFAULT true, creado_en timestamptz NOT NULL DEFAULT now());
CREATE INDEX miembros_empresa_empresa_idx ON miembros_empresa(empresa_id);
CREATE TABLE sesiones (id uuid PRIMARY KEY DEFAULT gen_random_uuid(), usuario_id uuid NOT NULL REFERENCES usuarios(id) ON DELETE RESTRICT, empresa_id uuid REFERENCES empresas(id) ON DELETE RESTRICT, rol text NOT NULL CHECK (rol IN ('PLATFORM_ADMIN','ADMIN','GESTOR','REVISOR','AUDITOR','PROVEEDOR')), token_hash bytea NOT NULL UNIQUE, expira_en timestamptz NOT NULL, revocada_en timestamptz, creado_en timestamptz NOT NULL DEFAULT now(), CONSTRAINT sesiones_contexto_valido CHECK ((rol = 'PLATFORM_ADMIN' AND empresa_id IS NULL) OR (rol <> 'PLATFORM_ADMIN' AND empresa_id IS NOT NULL)));
CREATE INDEX sesiones_usuario_idx ON sesiones(usuario_id);
GRANT SELECT, INSERT, UPDATE, DELETE ON empresas, usuarios, miembros_empresa, sesiones TO tendersecure_app;
-- +goose Down
DROP TABLE IF EXISTS sesiones;
DROP TABLE IF EXISTS miembros_empresa;
DROP TABLE IF EXISTS usuarios;
DROP TABLE IF EXISTS empresas;
