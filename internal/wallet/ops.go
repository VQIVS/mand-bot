package wallet

import "context"

type Repo interface {
	Create(ctx context.Context, wallet *Wallet) error
	GetByID(ctx context.Context, ID uint) (*Wallet, error)
	GetByUserID(ctx context.Context, userID uint) ([]*Wallet, error)
	Update(ctx context.Context, wallet *Wallet) error
}
