package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"tendersecure/internal/modules/identidad/domain"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type IdentidadService struct {
	db  *pgxpool.Pool
	ttl time.Duration
}

func NewIdentidadService(db *pgxpool.Pool, ttl time.Duration) *IdentidadService {
	return &IdentidadService{db: db, ttl: ttl}
}

func (s *IdentidadService) Register(ctx context.Context, email, password, first, last, oname, orut string) (domain.User, error) {
	h, e := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if e != nil {
		return domain.User{}, e
	}
	tx, e := s.db.Begin(ctx)
	if e != nil {
		return domain.User{}, e
	}
	defer tx.Rollback(ctx)
	var u domain.User
	e = tx.QueryRow(ctx, `INSERT INTO usuarios(correo,password_hash,nombre_completo) VALUES($1,$2,$3) RETURNING id,correo,nombre_completo`, strings.ToLower(strings.TrimSpace(email)), string(h), strings.TrimSpace(first+" "+last)).Scan(&u.ID, &u.Email, &u.FullName)
	if e != nil {
		return u, e
	}
	var cid string
	e = tx.QueryRow(ctx, `INSERT INTO empresas(rut,razon_social,correo_contacto,es_mandante) VALUES($1,$2,$3,true) RETURNING id`, orut, oname, email).Scan(&cid)
	if e != nil {
		return u, e
	}
	_, e = tx.Exec(ctx, `INSERT INTO miembros_empresa(empresa_id,usuario_id,rol) VALUES($1,$2,'ADMIN')`, cid, u.ID)
	u.Role = domain.Admin
	u.CompanyID = &cid
	if e != nil {
		return u, e
	}
	return u, tx.Commit(ctx)
}

func (s *IdentidadService) Login(ctx context.Context, email, password string) (domain.User, string, error) {
	var u domain.User
	var h string
	var active bool
	var role, company *string
	e := s.db.QueryRow(ctx, `SELECT u.id,u.correo,u.nombre_completo,u.password_hash,u.activo,CASE WHEN u.es_admin_plataforma THEN 'PLATFORM_ADMIN' ELSE me.rol END,me.empresa_id::text FROM usuarios u LEFT JOIN miembros_empresa me ON me.usuario_id=u.id AND me.activo WHERE u.correo=$1 LIMIT 1`, strings.ToLower(strings.TrimSpace(email))).Scan(&u.ID, &u.Email, &u.FullName, &h, &active, &role, &company)
	if e != nil || !active || role == nil || bcrypt.CompareHashAndPassword([]byte(h), []byte(password)) != nil {
		return u, "", domain.ErrInvalidCredentials
	}
	u.Role = *role
	u.CompanyID = company
	b := make([]byte, 32)
	rand.Read(b)
	token := hex.EncodeToString(b)
	sum := sha256.Sum256([]byte(token))
	_, e = s.db.Exec(ctx, `INSERT INTO sesiones(usuario_id,empresa_id,rol,token_hash,expira_en) VALUES($1,$2,$3,$4,$5)`, u.ID, u.CompanyID, u.Role, sum[:], time.Now().Add(s.ttl))
	return u, token, e
}

func (s *IdentidadService) ListUsers(ctx context.Context) ([]domain.User, error) {
	rows, err := s.db.Query(ctx, `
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
