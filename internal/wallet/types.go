package wallet

import (
	"bot/internal/user"

	"gorm.io/gorm"
)

type Wallet struct {
	gorm.Model
	UserID  uint
	User    *user.User
	Balance int
}
