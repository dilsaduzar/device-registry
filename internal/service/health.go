package service

type HealthService struct{}

// NewHealthService yeni bir HealthService oluşturur.
func NewHealthService() *HealthService {
	return &HealthService{}
}

// Message health endpoint'inin döneceği mesajı verir.
func (s *HealthService) Message() string {
	return "hello world"
}
