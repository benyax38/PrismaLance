package dto

type RegisterRequest struct {
	Email            string `json:"email"`
	Password         string `json:"password"`
	FirstName        string `json:"first_name"`
	LastName         string `json:"last_name"`
	OrganizationName string `json:"organization_name"`
	OrganizationRUT  string `json:"organization_rut"`
}
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
