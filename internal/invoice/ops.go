package invoice

import "context"

type Repo interface {
	Create(ctx context.Context, invoice *Invoice) error
	GetByID(ctx context.Context, id uint) (*Invoice, error)
	GetByUserID(ctx context.Context, userID uint) ([]*Invoice, error)
	GetByWalletID(ctx context.Context, walletID uint) ([]*Invoice, error)
	Update(ctx context.Context, invoice *Invoice) error
}
