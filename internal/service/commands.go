package service

// RegisterCommand, use case'in girdisidir. HTTP'deki JSON DTO'dan ayrıdır;
// böylece service katmanı JSON formatına bağımlı olmaz.
type RegisterCommand struct {
	OrgID    string
	Name     string
	Platform string
}
