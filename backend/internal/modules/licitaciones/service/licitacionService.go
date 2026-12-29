package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"tendersecure/internal/modules/licitaciones/domain"
	"tendersecure/internal/modules/licitaciones/dto"
	"tendersecure/internal/modules/licitaciones/repository"
)

type LicitacionService struct {
	repo *repository.LicitacionRepository
}

func NewLicitacionService(repo *repository.LicitacionRepository) *LicitacionService {
	return &LicitacionService{repo: repo}
}

func (s *LicitacionService) Create(ctx context.Context, in dto.CrearLicitacionDTO) (domain.Licitacion, error) {
	titulo := strings.TrimSpace(in.Titulo)
	if titulo == "" || strings.TrimSpace(in.EmpresaMandanteID) == "" || strings.TrimSpace(in.CreadoPorID) == "" {
		return domain.Licitacion{}, domain.ErrInvalidInput
	}
	moneda := strings.ToUpper(strings.TrimSpace(in.Moneda))
	if moneda == "" {
		moneda = "CLP"
	}

	b := make([]byte, 3)
	_, _ = rand.Read(b)
	codigo := fmt.Sprintf("LIC-%d-%s", time.Now().UTC().Year(), strings.ToUpper(hex.EncodeToString(b)))

	return s.repo.Create(ctx, domain.Licitacion{
		Codigo:             codigo,
		EmpresaMandanteID:  strings.TrimSpace(in.EmpresaMandanteID),
		CreadoPorID:        strings.TrimSpace(in.CreadoPorID),
		Titulo:             titulo,
		Descripcion:        strings.TrimSpace(in.Descripcion),
		Moneda:             moneda,
		MontoEstimado:      in.MontoEstimado,
		MontoEsPublico:     in.MontoEsPublico,
		FechaCierreOfertas: in.FechaCierreOfertas,
	})
}

func (s *LicitacionService) List(ctx context.Context, empresaMandanteID, empresaProveedoraID string) ([]domain.Licitacion, error) {
	if empresaMandanteID != "" {
		return s.repo.ListByMandante(ctx, empresaMandanteID)
	}
	if empresaProveedoraID != "" {
		return s.repo.ListByProveedor(ctx, empresaProveedoraID)
	}
	return s.repo.ListAll(ctx)
}

func (s *LicitacionService) GetDetalle(ctx context.Context, id string) (domain.LicitacionDetalle, error) {
	l, err := s.repo.GetByID(ctx, id)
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

func (s *LicitacionService) UpdateDraft(ctx context.Context, id string, in dto.ActualizarLicitacionDTO) (domain.Licitacion, error) {
	titulo := strings.TrimSpace(in.Titulo)
	if titulo == "" {
		return domain.Licitacion{}, domain.ErrInvalidInput
	}
	moneda := strings.ToUpper(strings.TrimSpace(in.Moneda))
	if moneda == "" {
		moneda = "CLP"
	}

	return s.repo.UpdateDraft(ctx, domain.Licitacion{
		ID:                 id,
		Titulo:             titulo,
		Descripcion:        strings.TrimSpace(in.Descripcion),
		Moneda:             moneda,
		MontoEstimado:      in.MontoEstimado,
		MontoEsPublico:     in.MontoEsPublico,
		FechaCierreOfertas: in.FechaCierreOfertas,
	})
}

func (s *LicitacionService) AddRequisito(ctx context.Context, licitacionID string, in dto.CrearRequisitoDTO) (domain.Requisito, error) {
	l, err := s.requireDraft(ctx, licitacionID)
	if err != nil {
		return domain.Requisito{}, err
	}
	nombre := strings.TrimSpace(in.Nombre)
	if nombre == "" {
		return domain.Requisito{}, domain.ErrInvalidInput
	}
	nivel := in.NivelDiaCero
	if nivel == 0 {
		nivel = 1
	}
	obligatorio := true
	if in.EsObligatorio != nil {
		obligatorio = *in.EsObligatorio
	}

	return s.repo.AddRequisito(ctx, domain.Requisito{
		LicitacionID:      l.ID,
		Categoria:         strings.ToUpper(strings.TrimSpace(in.Categoria)),
		NivelDiaCero:      nivel,
		Nombre:            nombre,
		Descripcion:       strings.TrimSpace(in.Descripcion),
		EsObligatorio:     obligatorio,
		RequiereVigencia:  in.RequiereVigencia,
		RevisorAsignadoID: in.RevisorAsignadoID,
		Orden:             in.Orden,
	})
}

func (s *LicitacionService) InviteProveedor(ctx context.Context, licitacionID string, in dto.InvitarProveedorDTO) (domain.Invitacion, error) {
	l, err := s.requireDraft(ctx, licitacionID)
	if err != nil {
		return domain.Invitacion{}, err
	}
	rut := strings.TrimSpace(in.RUTProveedor)
	invitadoPor := strings.TrimSpace(in.InvitadoPorID)
	if rut == "" || invitadoPor == "" {
		return domain.Invitacion{}, domain.ErrInvalidInput
	}
	provID, err := s.repo.FindEmpresaIDByRUT(ctx, rut)
	if err != nil {
		return domain.Invitacion{}, err
	}
	if provID == l.EmpresaMandanteID {
		return domain.Invitacion{}, domain.ErrInvalidInput
	}

	return s.repo.AddInvitacion(ctx, domain.Invitacion{
		LicitacionID:        l.ID,
		EmpresaMandanteID:   l.EmpresaMandanteID,
		EmpresaProveedoraID: provID,
		InvitadoPorID:       invitadoPor,
	})
}

func (s *LicitacionService) Publish(ctx context.Context, licitacionID string) (domain.Licitacion, error) {
	l, err := s.requireDraft(ctx, licitacionID)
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

func (s *LicitacionService) ChangeEstado(ctx context.Context, licitacionID string, in dto.CambiarEstadoLicitacionDTO) (domain.Licitacion, error) {
	l, err := s.repo.GetByID(ctx, licitacionID)
	if err != nil {
		return domain.Licitacion{}, err
	}

	nuevo := strings.ToUpper(strings.TrimSpace(in.Estado))
	if !isValidTransition(l.Estado, nuevo) {
		return domain.Licitacion{}, domain.ErrInvalidState
	}

	if nuevo == domain.EstadoAdjudicada {
		if in.EmpresaAdjudicadaID == nil || *in.EmpresaAdjudicadaID == "" {
			return domain.Licitacion{}, domain.ErrInvalidInput
		}
		invited, err := s.repo.IsProveedorInvited(ctx, l.ID, *in.EmpresaAdjudicadaID)
		if err != nil {
			return domain.Licitacion{}, err
		}
		if !invited {
			return domain.Licitacion{}, domain.ErrInvalidInput
		}
	}

	return s.repo.UpdateEstado(ctx, l.ID, nuevo, in.EmpresaAdjudicadaID)
}

func (s *LicitacionService) RespondInvitacion(ctx context.Context, licitacionID string, in dto.ResponderInvitacionDTO) (domain.Invitacion, error) {
	provID := strings.TrimSpace(in.EmpresaProveedoraID)
	nuevo := strings.ToUpper(strings.TrimSpace(in.Estado))
	if provID == "" || (nuevo != domain.InvAceptada && nuevo != domain.InvRechazada) {
		return domain.Invitacion{}, domain.ErrInvalidInput
	}
	l, err := s.repo.GetByID(ctx, licitacionID)
	if err != nil {
		return domain.Invitacion{}, err
	}
	if l.Estado != domain.EstadoPublicada {
		return domain.Invitacion{}, domain.ErrInvalidState
	}
	return s.repo.RespondInvitacion(ctx, l.ID, provID, nuevo)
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
