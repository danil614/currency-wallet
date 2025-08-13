package postgres

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"gw-currency-wallet/internal/storages"
)

var ErrInsufficientFunds = errors.New("insufficient funds")

func (p *PG) CreateUser(ctx context.Context, u *storages.User) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var id int64
	err = tx.QueryRow(ctx,
		`INSERT INTO users(username,email,password) VALUES($1,$2,$3) RETURNING id`,
		u.Username, u.Email, u.Password).Scan(&id)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx,
		`INSERT INTO balances(user_id) VALUES($1)`, id)
	if err != nil {
		return err
	}
	u.ID = id
	return tx.Commit(ctx)
}

func (p *PG) GetUserByUsername(ctx context.Context, username string) (*storages.User, error) {
	u := &storages.User{}
	err := p.pool.QueryRow(ctx, `SELECT id,username,email,password,created_at FROM users WHERE username=$1`, username).
		Scan(&u.ID, &u.Username, &u.Email, &u.Password, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return u, err
}

func (p *PG) GetUserBalances(ctx context.Context, userID int64) (*storages.Balance, error) {
	b := &storages.Balance{}
	err := p.pool.QueryRow(ctx,
		`SELECT usd,rub,eur FROM balances WHERE user_id=$1`, userID).
		Scan(&b.USD, &b.RUB, &b.EUR)
	b.UserID = userID
	return b, err
}

func (p *PG) AddFunds(ctx context.Context, uid int64, cur string, amt float32) error {
	_, err := p.pool.Exec(ctx,
		`UPDATE balances SET `+cur+` = `+cur+` + $1 WHERE user_id=$2`, amt, uid)
	return err
}

func (p *PG) Withdraw(ctx context.Context, uid int64, cur string, amt float32) error {
	ct, err := p.pool.Exec(ctx,
		`UPDATE balances SET `+cur+` = `+cur+` - $1 
          WHERE user_id=$2 AND `+cur+` >= $1`, amt, uid)
	if err != nil {
		return err
	}
	// rowsAffected == 0 - денег не хватило
	if ct.RowsAffected() == 0 {
		return ErrInsufficientFunds
	}
	return nil
}

func (p *PG) Exchange(ctx context.Context, uid int64, from, to string, rate, amt float32) (*storages.Balance, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// списываем
	withdrawTag, err := tx.Exec(ctx, `UPDATE balances SET `+from+`=`+from+`-$1 WHERE user_id=$2 AND `+from+` >= $1`, amt, uid)
	if err != nil {
		return nil, err
	}
	if withdrawTag.RowsAffected() == 0 {
		return nil, ErrInsufficientFunds
	}

	// прибавляем
	ex := amt * rate
	_, err = tx.Exec(ctx, `UPDATE balances SET `+to+`=`+to+`+$1 WHERE user_id=$2`, ex, uid)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return p.GetUserBalances(ctx, uid)
}
