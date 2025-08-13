package storages

import "time"

type User struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Password  string    `json:"-"` // bcrypt hash
	CreatedAt time.Time `json:"created_at"`
}

type Balance struct {
	UserID int64   `json:"-"`
	USD    float32 `json:"USD"`
	RUB    float32 `json:"RUB"`
	EUR    float32 `json:"EUR"`
}
