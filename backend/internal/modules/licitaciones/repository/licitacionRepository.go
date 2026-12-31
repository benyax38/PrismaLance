package repository

import (
	"context"
	"errors"

	"tendersecure/internal/modules/licitaciones/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LicitacionRepository struct {
	db *pgxpool.Pool
}

func NewLicitacionRepository(db *pgxpool.Pool) *LicitacionRepository {
	return &LicitacionRepository{db: db}
}

func (r *LicitacionRepository) Create(ctx context.Context, l domain.Licitacion) (domain.Licitacion, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO licitaciones (
			codigo, empresa_mandante_id, creado_por_id,
			titulo, descripcion, moneda, monto_estimado, monto_es_publico,
			fecha_cierre_ofertas
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id::text, codigo, empresa_mandante_id::text, creado_por_id::text,
		          titulo, descripcion, moneda, monto_estimado, monto_es_publico,
		          estado, fecha_publicacion, fecha_cierre_ofertas, fecha_adjudicacion,
		          empresa_adjudicada_id::text, creado_en, actualizado_en
	`, l.Codigo, l.EmpresaMandanteID, l.CreadoPorID,
		l.Titulo, l.Descripcion, l.Moneda, l.MontoEstimado, l.MontoEsPublico,
		l.FechaCierreOfertas,
	).Scan(
		&l.ID, &l.Codigo, &l.EmpresaMandanteID, &l.CreadoPorID,
		&l.Titulo, &l.Descripcion, &l.Moneda, &l.MontoEstimado, &l.MontoEsPublico,
		&l.Estado, &l.FechaPublicacion, &l.FechaCierreOfertas, &l.FechaAdjudicacion,
		&l.EmpresaAdjudicadaID, &l.CreadoEn, &l.ActualizadoEn,
	)
	return l, mapPgError(err)
}

func (r *LicitacionRepository) ListAll(ctx context.Context) ([]domain.Licitacion, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id::text, codigo, empresa_mandante_id::text, creado_por_id::text,
		       titulo, descripcion, moneda, monto_estimado, monto_es_publico,
		       estado, fecha_publicacion, fecha_cierre_ofertas, fecha_adjudicacion,
		       empresa_adjudicada_id::text, creado_en, actualizado_en
		FROM licitaciones
		ORDER BY creado_en DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanLicitaciones(rows)
}

func (r *LicitacionRepository) ListByMandante(ctx context.Context, empresaID string) ([]domain.Licitacion, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id::text, codigo, empresa_mandante_id::text, creado_por_id::text,
		       titulo, descripcion, moneda, monto_estimado, monto_es_publico,
		       estado, fecha_publicacion, fecha_cierre_ofertas, fecha_adjudicacion,
		       empresa_adjudicada_id::text, creado_en, actualizado_en
		FROM licitaciones
		WHERE empresa_mandante_id = $1
		ORDER BY creado_en DESC
	`, empresaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanLicitaciones(rows)
}

func (r *LicitacionRepository) ListByProveedor(ctx context.Context, empresaProveedoraID string) ([]domain.Licitacion, error) {
	rows, err := r.db.Query(ctx, `
		SELECT l.id::text, l.codigo, l.empresa_mandante_id::text, l.creado_por_id::text,
		       l.titulo, l.descripcion, l.moneda,
		       CASE WHEN l.monto_es_publico THEN l.monto_estimado ELSE NULL END,
		       l.monto_es_publico,
		       l.estado, l.fecha_publicacion, l.fecha_cierre_ofertas, l.fecha_adjudicacion,
		       l.empresa_adjudicada_id::text, l.creado_en, l.actualizado_en
		FROM licitaciones l
		JOIN licitacion_invitaciones inv ON inv.licitacion_id = l.id
		WHERE inv.empresa_proveedora_id = $1
		  AND l.estado <> 'BORRADOR'
		ORDER BY l.creado_en DESC
	`, empresaProveedoraID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanLicitaciones(rows)
}

func (r *LicitacionRepository) GetByID(ctx context.Context, id string) (domain.Licitacion, error) {
	var l domain.Licitacion
	err := r.db.QueryRow(ctx, `
		SELECT id::text, codigo, empresa_mandante_id::text, creado_por_id::text,
		       titulo, descripcion, moneda, monto_estimado, monto_es_publico,
		       estado, fecha_publicacion, fecha_cierre_ofertas, fecha_adjudicacion,
		       empresa_adjudicada_id::text, creado_en, actualizado_en
		FROM licitaciones
		WHERE id = $1
	`, id).Scan(
		&l.ID, &l.Codigo, &l.EmpresaMandanteID, &l.CreadoPorID,
		&l.Titulo, &l.Descripcion, &l.Moneda, &l.MontoEstimado, &l.MontoEsPublico,
		&l.Estado, &l.FechaPublicacion, &l.FechaCierreOfertas, &l.FechaAdjudicacion,
		&l.EmpresaAdjudicadaID, &l.CreadoEn, &l.ActualizadoEn,
	)
	return l, mapPgError(err)
}

func (r *LicitacionRepository) UpdateDraft(ctx context.Context, l domain.Licitacion) (domain.Licitacion, error) {
	err := r.db.QueryRow(ctx, `
		UPDATE licitaciones
		SET titulo = $1, descripcion = $2, moneda = $3,
		    monto_estimado = $4, monto_es_publico = $5,
		    fecha_cierre_ofertas = $6, actualizado_en = now()
		WHERE id = $7 AND estado = 'BORRADOR'
		RETURNING id::text, codigo, empresa_mandante_id::text, creado_por_id::text,
		          titulo, descripcion, moneda, monto_estimado, monto_es_publico,
		          estado, fecha_publicacion, fecha_cierre_ofertas, fecha_adjudicacion,
		          empresa_adjudicada_id::text, creado_en, actualizado_en
	`, l.Titulo, l.Descripcion, l.Moneda,
		l.MontoEstimado, l.MontoEsPublico, l.FechaCierreOfertas,
		l.ID,
	).Scan(
		&l.ID, &l.Codigo, &l.EmpresaMandanteID, &l.CreadoPorID,
		&l.Titulo, &l.Descripcion, &l.Moneda, &l.MontoEstimado, &l.MontoEsPublico,
		&l.Estado, &l.FechaPublicacion, &l.FechaCierreOfertas, &l.FechaAdjudicacion,
		&l.EmpresaAdjudicadaID, &l.CreadoEn, &l.ActualizadoEn,
	)
	return l, mapPgError(err)
}

func (r *LicitacionRepository) AddRequisito(ctx context.Context, req domain.Requisito) (domain.Requisito, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO licitacion_requisitos (
			licitacion_id, categoria, nivel_dia_cero, nombre, descripcion,
			es_obligatorio, requiere_vigencia, revisor_asignado_id, orden
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id::text, licitacion_id::text, categoria, nivel_dia_cero, nombre,
		          descripcion, es_obligatorio, requiere_vigencia, revisor_asignado_id::text,
		          orden, creado_en
	`, req.LicitacionID, req.Categoria, req.NivelDiaCero, req.Nombre, req.Descripcion,
		req.EsObligatorio, req.RequiereVigencia, req.RevisorAsignadoID, req.Orden,
	).Scan(
		&req.ID, &req.LicitacionID, &req.Categoria, &req.NivelDiaCero, &req.Nombre,
		&req.Descripcion, &req.EsObligatorio, &req.RequiereVigencia, &req.RevisorAsignadoID,
		&req.Orden, &req.CreadoEn,
	)
	return req, mapPgError(err)
}

func (r *LicitacionRepository) ListRequisitos(ctx context.Context, licitacionID string) ([]domain.Requisito, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id::text, licitacion_id::text, categoria, nivel_dia_cero, nombre,
		       descripcion, es_obligatorio, requiere_vigencia, revisor_asignado_id::text,
		       orden, creado_en
		FROM licitacion_requisitos
		WHERE licitacion_id = $1
		ORDER BY nivel_dia_cero ASC, orden ASC, creado_en ASC
	`, licitacionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make([]domain.Requisito, 0)
	for rows.Next() {
		var item domain.Requisito
		if err := rows.Scan(
			&item.ID, &item.LicitacionID, &item.Categoria, &item.NivelDiaCero, &item.Nombre,
			&item.Descripcion, &item.EsObligatorio, &item.RequiereVigencia, &item.RevisorAsignadoID,
			&item.Orden, &item.CreadoEn,
		); err != nil {
			return nil, err
		}
		res = append(res, item)
	}
	return res, rows.Err()
}

func (r *LicitacionRepository) FindEmpresaIDByRUT(ctx context.Context, rut string) (string, error) {
	var id string
	err := r.db.QueryRow(ctx, `
		SELECT id::text
		FROM empresas
		WHERE upper(regexp_replace(rut, '[[:space:].-]', '', 'g')) = $1
		  AND activa = true
		ORDER BY id
		LIMIT 1
	`, rut).Scan(&id)
	return id, mapPgError(err)
}

func (r *LicitacionRepository) AddInvitacion(ctx context.Context, inv domain.Invitacion) (domain.Invitacion, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO licitacion_invitaciones (
			licitacion_id, empresa_mandante_id, empresa_proveedora_id, invitado_por_id
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id::text, licitacion_id::text, empresa_mandante_id::text,
		          empresa_proveedora_id::text, estado, invitado_por_id::text, creado_en
	`, inv.LicitacionID, inv.EmpresaMandanteID, inv.EmpresaProveedoraID, inv.InvitadoPorID).Scan(
		&inv.ID, &inv.LicitacionID, &inv.EmpresaMandanteID,
		&inv.EmpresaProveedoraID, &inv.Estado, &inv.InvitadoPorID, &inv.CreadoEn,
	)
	return inv, mapPgError(err)
}

func (r *LicitacionRepository) ListInvitaciones(ctx context.Context, licitacionID string) ([]domain.Invitacion, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id::text, licitacion_id::text, empresa_mandante_id::text,
		       empresa_proveedora_id::text, estado, invitado_por_id::text, creado_en
		FROM licitacion_invitaciones
		WHERE licitacion_id = $1
		ORDER BY creado_en ASC
	`, licitacionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make([]domain.Invitacion, 0)
	for rows.Next() {
		var item domain.Invitacion
		if err := rows.Scan(
			&item.ID, &item.LicitacionID, &item.EmpresaMandanteID,
			&item.EmpresaProveedoraID, &item.Estado, &item.InvitadoPorID, &item.CreadoEn,
		); err != nil {
			return nil, err
		}
		res = append(res, item)
	}
	return res, rows.Err()
}

func (r *LicitacionRepository) IsProveedorInvited(ctx context.Context, licitacionID, empresaProveedoraID string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM licitacion_invitaciones
			WHERE licitacion_id = $1 AND empresa_proveedora_id = $2
		)
	`, licitacionID, empresaProveedoraID).Scan(&exists)
	return exists, err
}

func (r *LicitacionRepository) CountRequisitosYInvitaciones(ctx context.Context, licitacionID string) (int, int, error) {
	var reqCount, invCount int
	err := r.db.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM licitacion_requisitos WHERE licitacion_id = $1),
			(SELECT COUNT(*) FROM licitacion_invitaciones WHERE licitacion_id = $1)
	`, licitacionID).Scan(&reqCount, &invCount)
	return reqCount, invCount, err
}

func (r *LicitacionRepository) Publish(ctx context.Context, licitacionID string) (domain.Licitacion, error) {
	var l domain.Licitacion
	err := r.db.QueryRow(ctx, `
		UPDATE licitaciones
		SET estado = 'PUBLICADA', fecha_publicacion = now(), actualizado_en = now()
		WHERE id = $1 AND estado = 'BORRADOR'
		RETURNING id::text, codigo, empresa_mandante_id::text, creado_por_id::text,
		          titulo, descripcion, moneda, monto_estimado, monto_es_publico,
		          estado, fecha_publicacion, fecha_cierre_ofertas, fecha_adjudicacion,
		          empresa_adjudicada_id::text, creado_en, actualizado_en
	`, licitacionID).Scan(
		&l.ID, &l.Codigo, &l.EmpresaMandanteID, &l.CreadoPorID,
		&l.Titulo, &l.Descripcion, &l.Moneda, &l.MontoEstimado, &l.MontoEsPublico,
		&l.Estado, &l.FechaPublicacion, &l.FechaCierreOfertas, &l.FechaAdjudicacion,
		&l.EmpresaAdjudicadaID, &l.CreadoEn, &l.ActualizadoEn,
	)
	return l, mapPgError(err)
}

func (r *LicitacionRepository) UpdateEstado(ctx context.Context, licitacionID, nuevoEstado string, empresaAdjudicadaID *string) (domain.Licitacion, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return domain.Licitacion{}, err
	}
	defer tx.Rollback(ctx)

	var l domain.Licitacion
	err = tx.QueryRow(ctx, `
		UPDATE licitaciones
		SET estado = $1,
		    empresa_adjudicada_id = COALESCE($2, empresa_adjudicada_id),
		    fecha_adjudicacion = CASE WHEN $1 = 'ADJUDICADA' THEN now() ELSE fecha_adjudicacion END,
		    actualizado_en = now()
		WHERE id = $3
		RETURNING id::text, codigo, empresa_mandante_id::text, creado_por_id::text,
		          titulo, descripcion, moneda, monto_estimado, monto_es_publico,
		          estado, fecha_publicacion, fecha_cierre_ofertas, fecha_adjudicacion,
		          empresa_adjudicada_id::text, creado_en, actualizado_en
	`, nuevoEstado, empresaAdjudicadaID, licitacionID).Scan(
		&l.ID, &l.Codigo, &l.EmpresaMandanteID, &l.CreadoPorID,
		&l.Titulo, &l.Descripcion, &l.Moneda, &l.MontoEstimado, &l.MontoEsPublico,
		&l.Estado, &l.FechaPublicacion, &l.FechaCierreOfertas, &l.FechaAdjudicacion,
		&l.EmpresaAdjudicadaID, &l.CreadoEn, &l.ActualizadoEn,
	)
	if err != nil {
		return l, mapPgError(err)
	}

	if nuevoEstado == domain.EstadoAdjudicada && empresaAdjudicadaID != nil {
		_, err = tx.Exec(ctx, `
			UPDATE licitacion_invitaciones
			SET estado = 'ADJUDICADA'
			WHERE licitacion_id = $1 AND empresa_proveedora_id = $2
		`, licitacionID, *empresaAdjudicadaID)
		if err != nil {
			return l, mapPgError(err)
		}
	}

	return l, tx.Commit(ctx)
}

func (r *LicitacionRepository) RespondInvitacion(ctx context.Context, licitacionID, empresaProveedoraID, nuevoEstado string) (domain.Invitacion, error) {
	var inv domain.Invitacion
	err := r.db.QueryRow(ctx, `
		UPDATE licitacion_invitaciones
		SET estado = $1
		WHERE licitacion_id = $2
		  AND empresa_proveedora_id = $3
		  AND estado = 'INVITADO'
		RETURNING id::text, licitacion_id::text, empresa_mandante_id::text,
		          empresa_proveedora_id::text, estado, invitado_por_id::text, creado_en
	`, nuevoEstado, licitacionID, empresaProveedoraID).Scan(
		&inv.ID, &inv.LicitacionID, &inv.EmpresaMandanteID,
		&inv.EmpresaProveedoraID, &inv.Estado, &inv.InvitadoPorID, &inv.CreadoEn,
	)
	return inv, mapPgError(err)
}

func scanLicitaciones(rows pgx.Rows) ([]domain.Licitacion, error) {
	res := make([]domain.Licitacion, 0)
	for rows.Next() {
		var l domain.Licitacion
		if err := rows.Scan(
			&l.ID, &l.Codigo, &l.EmpresaMandanteID, &l.CreadoPorID,
			&l.Titulo, &l.Descripcion, &l.Moneda, &l.MontoEstimado, &l.MontoEsPublico,
			&l.Estado, &l.FechaPublicacion, &l.FechaCierreOfertas, &l.FechaAdjudicacion,
			&l.EmpresaAdjudicadaID, &l.CreadoEn, &l.ActualizadoEn,
		); err != nil {
			return nil, err
		}
		res = append(res, l)
	}
	return res, rows.Err()
}

func mapPgError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return domain.ErrConflict
		case "23503", "23514", "22P02":
			return domain.ErrInvalidInput
		}
	}
	return err
}
