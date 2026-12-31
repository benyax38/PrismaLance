package domain

import (
	"errors"
	"time"
)

const (
	EstadoBorrador     = "BORRADOR"
	EstadoPublicada    = "PUBLICADA"
	EstadoEnEvaluacion = "EN_EVALUACION"
	EstadoAdjudicada   = "ADJUDICADA"
	EstadoCerrada      = "CERRADA"
	EstadoCancelada    = "CANCELADA"

	InvInvitado      = "INVITADO"
	InvAceptada      = "ACEPTADA"
	InvRechazada     = "RECHAZADA"
	InvOfertaEnviada = "OFERTA_ENVIADA"
	InvAdjudicada    = "ADJUDICADA"
)

var (
	ErrNotFound           = errors.New("licitacion not found")
	ErrSupplierNotFound   = errors.New("supplier not found")
	ErrInvitationNotFound = errors.New("invitation not found")
	ErrForbidden          = errors.New("forbidden")
	ErrInvalidInput       = errors.New("invalid input")
	ErrInvalidState       = errors.New("invalid state transition")
	ErrConflict           = errors.New("resource conflict")
)

type Licitacion struct {
	ID                  string     `json:"id"`
	Codigo              string     `json:"codigo"`
	EmpresaMandanteID   string     `json:"empresa_mandante_id"`
	CreadoPorID         string     `json:"creado_por_id"`
	Titulo              string     `json:"titulo"`
	Descripcion         string     `json:"descripcion"`
	Moneda              string     `json:"moneda"`
	MontoEstimado       *float64   `json:"monto_estimado,omitempty"`
	MontoEsPublico      bool       `json:"monto_es_publico"`
	Estado              string     `json:"estado"`
	FechaPublicacion    *time.Time `json:"fecha_publicacion,omitempty"`
	FechaCierreOfertas  *time.Time `json:"fecha_cierre_ofertas,omitempty"`
	FechaAdjudicacion   *time.Time `json:"fecha_adjudicacion,omitempty"`
	EmpresaAdjudicadaID *string    `json:"empresa_adjudicada_id,omitempty"`
	CreadoEn            time.Time  `json:"creado_en"`
	ActualizadoEn       time.Time  `json:"actualizado_en"`
}

type Requisito struct {
	ID                string    `json:"id"`
	LicitacionID      string    `json:"licitacion_id"`
	Categoria         string    `json:"categoria"`
	NivelDiaCero      int16     `json:"nivel_dia_cero"`
	Nombre            string    `json:"nombre"`
	Descripcion       string    `json:"descripcion"`
	EsObligatorio     bool      `json:"es_obligatorio"`
	RequiereVigencia  bool      `json:"requiere_vigencia"`
	RevisorAsignadoID *string   `json:"revisor_asignado_id,omitempty"`
	Orden             int       `json:"orden"`
	CreadoEn          time.Time `json:"creado_en"`
}

type Invitacion struct {
	ID                  string    `json:"id"`
	LicitacionID        string    `json:"licitacion_id"`
	EmpresaMandanteID   string    `json:"empresa_mandante_id"`
	EmpresaProveedoraID string    `json:"empresa_proveedora_id"`
	Estado              string    `json:"estado"`
	InvitadoPorID       string    `json:"invitado_por_id"`
	CreadoEn            time.Time `json:"creado_en"`
}

type LicitacionDetalle struct {
	Licitacion   Licitacion   `json:"licitacion"`
	Requisitos   []Requisito  `json:"requisitos"`
	Invitaciones []Invitacion `json:"invitaciones,omitempty"`
}

