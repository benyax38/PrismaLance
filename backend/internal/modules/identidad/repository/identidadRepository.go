package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"tendersecure/internal/modules/identidad/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthRecord struct {
	User         domain.User
	PasswordHash string
	Active       bool
	Role         *string
}

type IdentidadRepository struct {
	db *pgxpool.Pool
}

func NewIdentidadRepository(db *pgxpool.Pool) *IdentidadRepository {
	return &IdentidadRepository{db: db}
}

func (r *IdentidadRepository) CreateUserWithCompany(
	ctx context.Context,
	email string,
	passwordHash string,
	fullName string,
	orgRUT string,
	orgName string,
	role string,
) (domain.User, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return domain.User{}, err
	}
	defer tx.Rollback(ctx)

	cleanEmail := strings.ToLower(strings.TrimSpace(email))

	var u domain.User
	err = tx.QueryRow(ctx, `
		INSERT INTO usuarios (correo, password_hash, nombre_completo)
		VALUES ($1, $2, $3)
		RETURNING id::text, correo, nombre_completo
	`, cleanEmail, passwordHash, strings.TrimSpace(fullName)).Scan(&u.ID, &u.Email, &u.FullName)
	if err != nil {
		return domain.User{}, err
	}

	var companyID string
	err = tx.QueryRow(ctx, `
		INSERT INTO empresas (rut, razon_social, correo_contacto, es_mandante)
		VALUES ($1, $2, $3, true)
		RETURNING id::text
	`, strings.TrimSpace(orgRUT), strings.TrimSpace(orgName), cleanEmail).Scan(&companyID)
	if err != nil {
		return domain.User{}, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO miembros_empresa (empresa_id, usuario_id, rol)
		VALUES ($1, $2, $3)
	`, companyID, u.ID, role)
	if err != nil {
		return domain.User{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.User{}, err
	}

	u.Role = role
	u.CompanyID = &companyID
	return u, nil
}

func (r *IdentidadRepository) GetAuthByEmail(ctx context.Context, email string) (AuthRecord, error) {
	var rec AuthRecord
	err := r.db.QueryRow(ctx, `
		SELECT
			u.id::text,
			u.correo,
			u.nombre_completo,
			u.password_hash,
			u.activo,
			CASE WHEN u.es_admin_plataforma THEN 'PLATFORM_ADMIN' ELSE me.rol END,
			me.empresa_id::text
		FROM usuarios u
		LEFT JOIN miembros_empresa me ON me.usuario_id = u.id AND me.activo
		WHERE u.correo = $1
		LIMIT 1
	`, strings.ToLower(strings.TrimSpace(email))).Scan(
		&rec.User.ID,
		&rec.User.Email,
		&rec.User.FullName,
		&rec.PasswordHash,
		&rec.Active,
		&rec.Role,
		&rec.User.CompanyID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return AuthRecord{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return AuthRecord{}, err
	}
	return rec, nil
}

func (r *IdentidadRepository) CreateSession(
	ctx context.Context,
	userID string,
	companyID *string,
	role string,
	tokenHash []byte,
	expiresAt time.Time,
) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO sesiones (usuario_id, empresa_id, rol, token_hash, expira_en)
		VALUES ($1, $2, $3, $4, $5)
	`, userID, companyID, role, tokenHash, expiresAt)
	return err
}

func (r *IdentidadRepository) ListUsers(ctx context.Context) ([]domain.User, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			u.id::text,
			u.correo,
			u.nombre_completo,
			CASE WHEN u.es_admin_plataforma THEN 'PLATFORM_ADMIN' ELSE COALESCE(me.rol, '') END,
			me.empresa_id::text
		FROM usuarios u
		LEFT JOIN miembros_empresa me ON me.usuario_id = u.id AND me.activo = true
		WHERE u.activo = true
		ORDER BY u.creado_en DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]domain.User, 0)
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Email, &u.FullName, &u.Role, &u.CompanyID); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *IdentidadRepository) GetUserByID(ctx context.Context, id string) (domain.User, error) {
	var user domain.User
	err := r.db.QueryRow(ctx, `
		SELECT
			u.id::text,
			u.correo,
			u.nombre_completo,
			CASE WHEN u.es_admin_plataforma THEN 'PLATFORM_ADMIN' ELSE COALESCE(me.rol, '') END,
			me.empresa_id::text
		FROM usuarios u
		LEFT JOIN miembros_empresa me ON me.usuario_id = u.id AND me.activo = true
		WHERE u.id = $1 AND u.activo = true
	`, id).Scan(&user.ID, &user.Email, &user.FullName, &user.Role, &user.CompanyID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}
