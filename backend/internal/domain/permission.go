package domain

type Role string
type Permission string

const (
	Admin     Role = "admin"
	Comprador Role = "comprador"
	Proveedor Role = "proveedor"

	CrearLicitacion Permission = "licitacion:crear"
	EnviarOferta    Permission = "oferta:enviar"
)

var AllRoles = []Role{Admin, Comprador, Proveedor}

var rolePerms = map[Role][]Permission{
	Admin:     {CrearLicitacion},
	Comprador: {CrearLicitacion},
	Proveedor: {EnviarOferta},
}
