package customer

import "context"

type Repository interface {
	Create(ctx context.Context, customer *Customer) error
	FindByID(ctx context.Context, id uint64) (*Customer, error)
}
