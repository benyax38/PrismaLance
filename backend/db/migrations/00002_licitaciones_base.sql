-- +goose Up
-- Módulo Licitaciones (MVP): cabecera, invitaciones cerradas y requisitos documentales

CREATE TABLE licitaciones (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    codigo                text NOT NULL UNIQUE,
    empresa_mandante_id   uuid NOT NULL REFERENCES empresas (id) ON DELETE RESTRICT,
    creado_por_id         uuid NOT NULL REFERENCES usuarios (id) ON DELETE RESTRICT,

    titulo                text NOT NULL CHECK (btrim(titulo) <> '' AND char_length(titulo) <= 200),
    descripcion           text NOT NULL DEFAULT '' CHECK (char_length(descripcion) <= 4000),
    moneda                text NOT NULL DEFAULT 'CLP' CHECK (moneda IN ('CLP', 'UF', 'USD')),
    monto_estimado        numeric(18, 2) CHECK (monto_estimado IS NULL OR monto_estimado > 0),
    monto_es_publico      boolean NOT NULL DEFAULT false,

    estado                text NOT NULL DEFAULT 'BORRADOR' CHECK (estado IN (
                              'BORRADOR',
                              'PUBLICADA',
                              'EN_EVALUACION',
                              'ADJUDICADA',
                              'CERRADA',
                              'CANCELADA'
                          )),

    fecha_publicacion     timestamptz,
    fecha_cierre_ofertas  timestamptz,
    fecha_adjudicacion    timestamptz,

    empresa_adjudicada_id uuid REFERENCES empresas (id) ON DELETE RESTRICT,
    creado_en             timestamptz NOT NULL DEFAULT now(),
    actualizado_en        timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT licitaciones_id_mandante_uk UNIQUE (id, empresa_mandante_id),
    CONSTRAINT licitaciones_fechas_validas CHECK (
        fecha_publicacion IS NULL OR fecha_cierre_ofertas IS NULL OR
        fecha_cierre_ofertas > fecha_publicacion
    ),
    CONSTRAINT licitaciones_adjudicacion_coherente CHECK (
        (estado = 'ADJUDICADA' AND empresa_adjudicada_id IS NOT NULL AND fecha_adjudicacion IS NOT NULL) OR
        (estado <> 'ADJUDICADA')
    )
);

CREATE INDEX licitaciones_mandante_estado_idx ON licitaciones (empresa_mandante_id, estado);

CREATE TABLE licitacion_invitaciones (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    licitacion_id         uuid NOT NULL REFERENCES licitaciones (id) ON DELETE RESTRICT,
    empresa_mandante_id   uuid NOT NULL REFERENCES empresas (id) ON DELETE RESTRICT,
    empresa_proveedora_id uuid NOT NULL REFERENCES empresas (id) ON DELETE RESTRICT,
    estado                text NOT NULL DEFAULT 'INVITADO' CHECK (estado IN (
                              'INVITADO',
                              'ACEPTADA',
                              'RECHAZADA',
                              'OFERTA_ENVIADA',
                              'ADJUDICADA'
                          )),
    invitado_por_id       uuid NOT NULL REFERENCES usuarios (id) ON DELETE RESTRICT,
    creado_en             timestamptz NOT NULL DEFAULT now(),
    actualizado_en        timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT licitacion_inv_unica UNIQUE (licitacion_id, empresa_proveedora_id),
    CONSTRAINT licitacion_sin_autoinvitacion CHECK (empresa_mandante_id <> empresa_proveedora_id),
    CONSTRAINT licitacion_inv_mandante_fk FOREIGN KEY (licitacion_id, empresa_mandante_id)
        REFERENCES licitaciones (id, empresa_mandante_id) ON DELETE RESTRICT
);

CREATE INDEX licitacion_inv_proveedor_idx ON licitacion_invitaciones (empresa_proveedora_id, estado);

ALTER TABLE licitaciones
    ADD CONSTRAINT licitaciones_ganador_invitado_fk
    FOREIGN KEY (id, empresa_adjudicada_id)
    REFERENCES licitacion_invitaciones (licitacion_id, empresa_proveedora_id)
    ON DELETE RESTRICT;

CREATE TABLE licitacion_requisitos (
    id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    licitacion_id       uuid NOT NULL REFERENCES licitaciones (id) ON DELETE RESTRICT,
    categoria           text NOT NULL CHECK (
                            btrim(categoria) <> '' AND
                            char_length(categoria) <= 80 AND
                            categoria = upper(btrim(categoria))
                        ),
    nivel_dia_cero      smallint NOT NULL DEFAULT 1 CHECK (nivel_dia_cero IN (1, 2)),
    nombre              text NOT NULL CHECK (btrim(nombre) <> '' AND char_length(nombre) <= 200),
    descripcion         text NOT NULL DEFAULT '' CHECK (char_length(descripcion) <= 2000),
    es_obligatorio      boolean NOT NULL DEFAULT true,
    requiere_vigencia   boolean NOT NULL DEFAULT false,
    revisor_asignado_id uuid REFERENCES usuarios (id) ON DELETE RESTRICT,
    orden               integer NOT NULL DEFAULT 0 CHECK (orden >= 0),
    creado_en           timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX licitacion_req_licitacion_idx ON licitacion_requisitos (licitacion_id, nivel_dia_cero, orden);

GRANT SELECT, INSERT, UPDATE, DELETE ON licitaciones, licitacion_invitaciones, licitacion_requisitos TO tendersecure_app;

-- +goose Down
ALTER TABLE IF EXISTS licitaciones DROP CONSTRAINT IF EXISTS licitaciones_ganador_invitado_fk;
DROP TABLE IF EXISTS licitacion_requisitos;
DROP TABLE IF EXISTS licitacion_invitaciones;
DROP TABLE IF EXISTS licitaciones;
