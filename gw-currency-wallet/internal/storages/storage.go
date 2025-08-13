package storages

import "context"

type Storage interface {
	CreateUser(ctx context.Context, u *User) error
	GetUserByUsername(ctx context.Context, username string) (*User, error)
	GetUserBalances(ctx context.Context, userID int64) (*Balance, error)
	AddFunds(ctx context.Context, userID int64, currency string, amount float32) error
	Withdraw(ctx context.Context, userID int64, currency string, amount float32) error
	Exchange(ctx context.Context, userID int64, from, to string, rate, amount float32) (newBal *Balance, err error)
	Close()
}
