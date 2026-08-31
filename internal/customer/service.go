package customer

import "context"

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) Create(
	ctx context.Context,
	customer *Customer,
) error {
	return s.repository.Create(ctx, customer)
}

func (s *Service) FindByID(
	ctx context.Context,
	id uint64,
) (*Customer, error) {
	return s.repository.FindByID(ctx, id)
}
