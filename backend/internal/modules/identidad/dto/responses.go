package dto

type UserResponse struct {
	ID        string  `json:"id"`
	Email     string  `json:"correo"`
	FullName  string  `json:"nombre_completo"`
	Role      string  `json:"rol"`
	CompanyID *string `json:"empresa_id,omitempty"`
}
