package user

import "context"

type Repo interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, ID uint) (*User, error)
	GetByPhone(ctx context.Context, phone string) (*User, error)
	Update(ctx context.Context, user *User) error
}
