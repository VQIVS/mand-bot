package invoice

import (
	"bot/internal/product"
	"bot/internal/user"
	"bot/internal/wallet"

	"gorm.io/gorm"
)

type Status string

const (
	StatusSuccess Status = "success"
	StatusFailed  Status = "failed"
	StatusPending Status = "pending"
)

type Invoice struct {
	gorm.Model
	UserID    uint
	User      *user.User
	ProductID uint
	Product   *product.Product
	WalletID  uint
	Wallet    *wallet.Wallet
	Amount    int
	Status    Status
}
