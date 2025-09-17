package models

type RegisterRequest struct {
	Email        string `json:"email"          validate:"required,email"`
	UserName     string `json:"username"       validate:"required,username"`
	Password     string `json:"password"       validate:"required,min=6,max=20"`
	LineId       string `json:"line_id"        validate:"omitempty,lineid"`
	PhoneNumber  string `json:"phone_number"   validate:"required,numeric,len=10,startswith=0"`
	BusinessType string `json:"business_type"  validate:"required,business_allowed"`
	WebURL       string `json:"web_url"        validate:"required,subdomain"`
}
