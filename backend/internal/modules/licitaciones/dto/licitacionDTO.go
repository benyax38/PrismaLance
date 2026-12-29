package dto

import "time"

type CrearLicitacionDTO struct {
	EmpresaMandanteID  string     `json:"empresa_mandante_id"`
	CreadoPorID        string     `json:"creado_por_id"`
	Titulo             string     `json:"titulo"`
	Descripcion        string     `json:"descripcion"`
	Moneda             string     `json:"moneda"`
	MontoEstimado      *float64   `json:"monto_estimado"`
	MontoEsPublico     bool       `json:"monto_es_publico"`
	FechaCierreOfertas *time.Time `json:"fecha_cierre_ofertas"`
}

type ActualizarLicitacionDTO struct {
	Titulo             string     `json:"titulo"`
	Descripcion        string     `json:"descripcion"`
	Moneda             string     `json:"moneda"`
	MontoEstimado      *float64   `json:"monto_estimado"`
	MontoEsPublico     bool       `json:"monto_es_publico"`
	FechaCierreOfertas *time.Time `json:"fecha_cierre_ofertas"`
}

type CrearRequisitoDTO struct {
	Categoria         string  `json:"categoria"`
	NivelDiaCero      int16   `json:"nivel_dia_cero"`
	Nombre            string  `json:"nombre"`
	Descripcion       string  `json:"descripcion"`
	EsObligatorio     *bool   `json:"es_obligatorio"`
	RequiereVigencia  bool    `json:"requiere_vigencia"`
	RevisorAsignadoID *string `json:"revisor_asignado_id"`
	Orden             int     `json:"orden"`
}

type InvitarProveedorDTO struct {
	RUTProveedor  string `json:"rut_proveedor"`
	InvitadoPorID string `json:"invitado_por_id"`
}

type CambiarEstadoLicitacionDTO struct {
	Estado              string  `json:"estado"`
	EmpresaAdjudicadaID *string `json:"empresa_adjudicada_id"`
}

type ResponderInvitacionDTO struct {
	EmpresaProveedoraID string `json:"empresa_proveedora_id"`
	Estado              string `json:"estado"` // ACEPTADA | RECHAZADA
}
