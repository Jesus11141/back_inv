package dtos

type ServerCredentialsDTO struct {
	User string `json:"user"`
	Pass string `json:"pass"`
	Host string `json:"host"`
}

type SignedFileLocationDTO struct {
	URL    string               `json:"url"`
	Server ServerCredentialsDTO `json:"server"`
}

type GovernmentApiDTO struct {
	URL  string `json:"url"`
	User string `json:"user"`
	Pass string `json:"pass"`
}

type AuthorizedFileLocationDTO struct {
	URL    string               `json:"url"`
	Server ServerCredentialsDTO `json:"server"`
}

type GovernmentNotificationRequestDTO struct {
	SignedFile           SignedFileLocationDTO     `json:"file_signed"`
	Government           GovernmentApiDTO          `json:"government"`
	AuthorizedSignedFile AuthorizedFileLocationDTO `json:"file_signed_authorized"`
	CompanyRUC           string                    `json:"company_ruc"`
	BranchOffice         string                    `json:"branch_office"`
	PointOfSale          string                    `json:"point_of_sale"`
	ComprobantCode       string                    `json:"comprobant_code"`
	Metadata             map[string]string         `json:"metadata"`
}
