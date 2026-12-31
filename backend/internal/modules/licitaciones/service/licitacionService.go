package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"tendersecure/internal/modules/licitaciones/domain"
	"tendersecure/internal/modules/licitaciones/dto"
	"tendersecure/internal/modules/licitaciones/repository"

	"github.com/google/uuid"
)

const (
	maxTituloLen               = 200
	maxDescripcionLen          = 4000
	maxRequisitoNombreLen      = 200
	maxRequisitoDescripcionLen = 2000
)

var allowedCurrencies = map[string]struct{}{
	"CLP": {},
	"UF":  {},
	"USD": {},
}

type LicitacionService struct {
	repo *repository.LicitacionRepository
}

func NewLicitacionService(repo *repository.LicitacionRepository) *LicitacionService {
	return &LicitacionService{repo: repo}
}

// Create crea una licitación en BORRADOR. Valida UUIDs de empresa/usuario, título, moneda y monto positivo.
func (s *LicitacionService) Create(ctx context.Context, in dto.CrearLicitacionDTO) (domain.Licitacion, error) {
	empresaID, err := parseStrictUUID(in.EmpresaMandanteID)
	if err != nil {
		return domain.Licitacion{}, domain.ErrInvalidInput
	}
	creadorID, err := parseStrictUUID(in.CreadoPorID)
	if err != nil {
		return domain.Licitacion{}, domain.ErrInvalidInput
	}

	titulo := strings.Join(strings.Fields(in.Titulo), " ")
	descripcion := strings.TrimSpace(in.Descripcion)
	if titulo == "" || len(titulo) > maxTituloLen || len(descripcion) > maxDescripcionLen {
		return domain.Licitacion{}, domain.ErrInvalidInput
	}

	moneda, err := normalizeMoneda(in.Moneda)
	if err != nil {
		return domain.Licitacion{}, domain.ErrInvalidInput
	}
	if err := validateMonto(in.MontoEstimado); err != nil {
		return domain.Licitacion{}, domain.ErrInvalidInput
	}

	b := make([]byte, 3)
	_, _ = rand.Read(b)
	codigo := fmt.Sprintf("LIC-%d-%s", time.Now().UTC().Year(), strings.ToUpper(hex.EncodeToString(b)))

	return s.repo.Create(ctx, domain.Licitacion{
		Codigo:             codigo,
		EmpresaMandanteID:  empresaID,
		CreadoPorID:        creadorID,
		Titulo:             titulo,
		Descripcion:        descripcion,
		Moneda:             moneda,
		MontoEstimado:      in.MontoEstimado,
		MontoEsPublico:     in.MontoEsPublico,
		FechaCierreOfertas: in.FechaCierreOfertas,
	})
}

// List consulta licitaciones con filtros opcionales. Valida formato UUID si se envían filtros de empresa.
func (s *LicitacionService) List(ctx context.Context, empresaMandanteID, empresaProveedoraID string) ([]domain.Licitacion, error) {
	mandanteFiltro := strings.TrimSpace(empresaMandanteID)
	proveedorFiltro := strings.TrimSpace(empresaProveedoraID)

	if mandanteFiltro != "" {
		parsed, err := parseStrictUUID(mandanteFiltro)
		if err != nil {
			return nil, domain.ErrInvalidInput
		}
		return s.repo.ListByMandante(ctx, parsed)
	}
	if proveedorFiltro != "" {
		parsed, err := parseStrictUUID(proveedorFiltro)
		if err != nil {
			return nil, domain.ErrInvalidInput
		}
		return s.repo.ListByProveedor(ctx, parsed)
	}
	return s.repo.ListAll(ctx)
}

// GetDetalle obtiene cabecera, requisitos e invitaciones. Valida que el ID sea un UUID válido.
func (s *LicitacionService) GetDetalle(ctx context.Context, id string) (domain.LicitacionDetalle, error) {
	parsedID, err := parseStrictUUID(id)
	if err != nil {
		return domain.LicitacionDetalle{}, domain.ErrInvalidInput
	}
	l, err := s.repo.GetByID(ctx, parsedID)
	if err != nil {
		return domain.LicitacionDetalle{}, err
	}
	reqs, err := s.repo.ListRequisitos(ctx, l.ID)
	if err != nil {
		return domain.LicitacionDetalle{}, err
	}
	invs, err := s.repo.ListInvitaciones(ctx, l.ID)
	if err != nil {
		return domain.LicitacionDetalle{}, err
	}
	return domain.LicitacionDetalle{Licitacion: l, Requisitos: reqs, Invitaciones: invs}, nil
}

func (s *LicitacionService) ListInvitaciones(ctx context.Context, id string) ([]domain.Invitacion, error) {
	parsedID, err := parseStrictUUID(id)
	if err != nil {
		return nil, fmt.Errorf("%w: el ID de la licitación debe ser un UUID válido", domain.ErrInvalidInput)
	}
	licitacion, err := s.repo.GetByID(ctx, parsedID)
	if err != nil {
		return nil, err
	}
	return s.repo.ListInvitaciones(ctx, licitacion.ID)
}

// UpdateDraft actualiza campos de un borrador. Valida UUID, título, moneda y monto positivo.
func (s *LicitacionService) UpdateDraft(ctx context.Context, id string, in dto.ActualizarLicitacionDTO) (domain.Licitacion, error) {
	parsedID, err := parseStrictUUID(id)
	if err != nil {
		return domain.Licitacion{}, domain.ErrInvalidInput
	}
	titulo := strings.Join(strings.Fields(in.Titulo), " ")
	descripcion := strings.TrimSpace(in.Descripcion)
	if titulo == "" || len(titulo) > maxTituloLen || len(descripcion) > maxDescripcionLen {
		return domain.Licitacion{}, domain.ErrInvalidInput
	}

	moneda, err := normalizeMoneda(in.Moneda)
	if err != nil {
		return domain.Licitacion{}, domain.ErrInvalidInput
	}
	if err := validateMonto(in.MontoEstimado); err != nil {
		return domain.Licitacion{}, domain.ErrInvalidInput
	}

	return s.repo.UpdateDraft(ctx, domain.Licitacion{
		ID:                 parsedID,
		Titulo:             titulo,
		Descripcion:        descripcion,
		Moneda:             moneda,
		MontoEstimado:      in.MontoEstimado,
		MontoEsPublico:     in.MontoEsPublico,
		FechaCierreOfertas: in.FechaCierreOfertas,
	})
}

// AddRequisito agrega un requisito en BORRADOR. Valida UUID, estado, rangos, largos y revisor opcional.
func (s *LicitacionService) AddRequisito(ctx context.Context, licitacionID string, in dto.CrearRequisitoDTO) (domain.Requisito, error) {
	parsedID, err := parseStrictUUID(licitacionID)
	if err != nil {
		return domain.Requisito{}, domain.ErrInvalidInput
	}

	l, err := s.requireDraft(ctx, parsedID)
	if err != nil {
		return domain.Requisito{}, err
	}

	nombre := strings.Join(strings.Fields(in.Nombre), " ")
	descripcion := strings.TrimSpace(in.Descripcion)
	categoria := normalizeCategoria(in.Categoria)
	if nombre == "" || len(nombre) > maxRequisitoNombreLen || len(descripcion) > maxRequisitoDescripcionLen || categoria == "" {
		return domain.Requisito{}, domain.ErrInvalidInput
	}
	if in.Orden < 0 {
		return domain.Requisito{}, domain.ErrInvalidInput
	}

	nivel := in.NivelDiaCero
	if nivel == 0 {
		nivel = 1
	}
	if nivel != 1 && nivel != 2 {
		return domain.Requisito{}, domain.ErrInvalidInput
	}

	revisorID, err := normalizeOptionalUUID(in.RevisorAsignadoID)
	if err != nil {
		return domain.Requisito{}, domain.ErrInvalidInput
	}

	obligatorio := true
	if in.EsObligatorio != nil {
		obligatorio = *in.EsObligatorio
	}

	return s.repo.AddRequisito(ctx, domain.Requisito{
		LicitacionID:      l.ID,
		Categoria:         categoria,
		NivelDiaCero:      nivel,
		Nombre:            nombre,
		Descripcion:       descripcion,
		EsObligatorio:     obligatorio,
		RequiereVigencia:  in.RequiereVigencia,
		RevisorAsignadoID: revisorID,
		Orden:             in.Orden,
	})
}

// InviteProveedor registra una invitación en BORRADOR sin exigir auth de sesión.
// Valida UUIDs, estado de borrador, RUT no vacío, empresa existente, anti-auto-invitación y unicidad.
func (s *LicitacionService) InviteProveedor(ctx context.Context, licitacionID string, in dto.InvitarProveedorDTO) (domain.Invitacion, error) {
	parsedID, err := parseStrictUUID(licitacionID)
	if err != nil {
		return domain.Invitacion{}, fmt.Errorf("%w: el ID de la licitación debe ser un UUID válido", domain.ErrInvalidInput)
	}
	l, err := s.requireDraft(ctx, parsedID)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidState) {
			return domain.Invitacion{}, fmt.Errorf("%w: solo se puede invitar proveedores mientras la licitación está en BORRADOR", err)
		}
		return domain.Invitacion{}, err
	}

	rut := normalizeRUT(in.RUTProveedor)
	if rut == "" {
		return domain.Invitacion{}, fmt.Errorf("%w: rut_proveedor es obligatorio", domain.ErrInvalidInput)
	}
	invitadoPor, err := parseStrictUUID(in.InvitadoPorID)
	if err != nil {
		return domain.Invitacion{}, fmt.Errorf("%w: invitado_por_id debe ser un UUID válido", domain.ErrInvalidInput)
	}

	provID, err := s.repo.FindEmpresaIDByRUT(ctx, rut)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Invitacion{}, domain.ErrSupplierNotFound
		}
		return domain.Invitacion{}, err
	}
	if provID == l.EmpresaMandanteID {
		return domain.Invitacion{}, fmt.Errorf("%w: no se puede invitar a la empresa mandante como proveedora", domain.ErrInvalidInput)
	}

	return s.repo.AddInvitacion(ctx, domain.Invitacion{
		LicitacionID:        l.ID,
		EmpresaMandanteID:   l.EmpresaMandanteID,
		EmpresaProveedoraID: provID,
		InvitadoPorID:       invitadoPor,
	})
}

// Publish pasa una licitación de BORRADOR a PUBLICADA. Valida UUID, fecha futura y mínimos de requisitos/invitados.
func (s *LicitacionService) Publish(ctx context.Context, licitacionID string) (domain.Licitacion, error) {
	parsedID, err := parseStrictUUID(licitacionID)
	if err != nil {
		return domain.Licitacion{}, domain.ErrInvalidInput
	}
	l, err := s.requireDraft(ctx, parsedID)
	if err != nil {
		return domain.Licitacion{}, err
	}
	if l.FechaCierreOfertas == nil || !l.FechaCierreOfertas.After(time.Now().UTC()) {
		return domain.Licitacion{}, fmt.Errorf("%w: fecha_cierre_ofertas must be in the future", domain.ErrInvalidInput)
	}
	reqCount, invCount, err := s.repo.CountRequisitosYInvitaciones(ctx, l.ID)
	if err != nil {
		return domain.Licitacion{}, err
	}
	if reqCount < 1 || invCount < 1 {
		return domain.Licitacion{}, fmt.Errorf("%w: at least 1 requirement and 1 invited provider are required", domain.ErrInvalidInput)
	}
	return s.repo.Publish(ctx, l.ID)
}

// ChangeEstado transiciona el estado de la licitación. Valida UUID, máquina de estados y proveedor invitado al adjudicar.
func (s *LicitacionService) ChangeEstado(ctx context.Context, licitacionID string, in dto.CambiarEstadoLicitacionDTO) (domain.Licitacion, error) {
	parsedID, err := parseStrictUUID(licitacionID)
	if err != nil {
		return domain.Licitacion{}, domain.ErrInvalidInput
	}
	l, err := s.repo.GetByID(ctx, parsedID)
	if err != nil {
		return domain.Licitacion{}, err
	}

	nuevo := strings.ToUpper(strings.TrimSpace(in.Estado))
	if !isValidTransition(l.Estado, nuevo) {
		return domain.Licitacion{}, domain.ErrInvalidState
	}

	var adjudicadaID *string
	if nuevo == domain.EstadoAdjudicada {
		parsedAdj, err := normalizeOptionalUUID(in.EmpresaAdjudicadaID)
		if err != nil || parsedAdj == nil {
			return domain.Licitacion{}, domain.ErrInvalidInput
		}
		invited, err := s.repo.IsProveedorInvited(ctx, l.ID, *parsedAdj)
		if err != nil {
			return domain.Licitacion{}, err
		}
		if !invited {
			return domain.Licitacion{}, domain.ErrInvalidInput
		}
		adjudicadaID = parsedAdj
	}

	return s.repo.UpdateEstado(ctx, l.ID, nuevo, adjudicadaID)
}

// RespondInvitacion registra ACEPTADA o RECHAZADA. Valida UUIDs, estado permitido y licitación PUBLICADA.
func (s *LicitacionService) RespondInvitacion(ctx context.Context, licitacionID string, in dto.ResponderInvitacionDTO) (domain.Invitacion, error) {
	parsedID, err := parseStrictUUID(licitacionID)
	if err != nil {
		return domain.Invitacion{}, fmt.Errorf("%w: el ID de la licitación debe ser un UUID válido", domain.ErrInvalidInput)
	}
	provID, err := parseStrictUUID(in.EmpresaProveedoraID)
	if err != nil {
		return domain.Invitacion{}, fmt.Errorf("%w: empresa_proveedora_id debe ser un UUID válido", domain.ErrInvalidInput)
	}

	nuevo := strings.ToUpper(strings.TrimSpace(in.Estado))
	if nuevo != domain.InvAceptada && nuevo != domain.InvRechazada {
		return domain.Invitacion{}, fmt.Errorf("%w: estado debe ser ACEPTADA o RECHAZADA", domain.ErrInvalidInput)
	}

	l, err := s.repo.GetByID(ctx, parsedID)
	if err != nil {
		return domain.Invitacion{}, err
	}
	if l.Estado != domain.EstadoPublicada {
		return domain.Invitacion{}, fmt.Errorf("%w: solo se puede responder mientras la licitación está PUBLICADA", domain.ErrInvalidState)
	}
	invitacion, err := s.repo.RespondInvitacion(ctx, l.ID, provID, nuevo)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Invitacion{}, domain.ErrInvitationNotFound
	}
	return invitacion, err
}

func (s *LicitacionService) requireDraft(ctx context.Context, licitacionID string) (domain.Licitacion, error) {
	l, err := s.repo.GetByID(ctx, licitacionID)
	if err != nil {
		return domain.Licitacion{}, err
	}
	if l.Estado != domain.EstadoBorrador {
		return domain.Licitacion{}, domain.ErrInvalidState
	}
	return l, nil
}

func parseStrictUUID(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", domain.ErrInvalidInput
	}
	parsed, err := uuid.Parse(trimmed)
	if err != nil {
		return "", err
	}
	return parsed.String(), nil
}

func normalizeRUT(raw string) string {
	var normalized strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(raw)) {
		switch {
		case r == '.' || r == '-' || unicode.IsSpace(r):
		default:
			normalized.WriteRune(r)
		}
	}
	return normalized.String()
}

func normalizeMoneda(raw string) (string, error) {
	m := strings.ToUpper(strings.TrimSpace(raw))
	if m == "" {
		m = "CLP"
	}
	if _, ok := allowedCurrencies[m]; !ok {
		return "", domain.ErrInvalidInput
	}
	return m, nil
}

func validateMonto(monto *float64) error {
	if monto != nil && *monto <= 0 {
		return domain.ErrInvalidInput
	}
	return nil
}

func normalizeCategoria(raw string) string {
	collapsed := strings.Join(strings.Fields(raw), " ")
	return strings.ToUpper(collapsed)
}

func normalizeOptionalUUID(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil, nil
	}
	parsed, err := uuid.Parse(trimmed)
	if err != nil {
		return nil, err
	}
	val := parsed.String()
	return &val, nil
}

func isValidTransition(actual, nuevo string) bool {
	switch actual {
	case domain.EstadoBorrador:
		return nuevo == domain.EstadoCancelada
	case domain.EstadoPublicada:
		return nuevo == domain.EstadoEnEvaluacion || nuevo == domain.EstadoCancelada
	case domain.EstadoEnEvaluacion:
		return nuevo == domain.EstadoAdjudicada || nuevo == domain.EstadoCancelada
	case domain.EstadoAdjudicada:
		return nuevo == domain.EstadoCerrada
	default:
		return false
	}
}
