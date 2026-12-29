package payments

import "context"

type PaymentRepository interface {
	Create(ctx context.Context, payment PaymentIntent) error
	FindByID(ctx context.Context, id PaymentID) (PaymentIntent, error)
}
