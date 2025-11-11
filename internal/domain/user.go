package domain

import "time"

type User struct {
	ID         int       `db:"id"`
	Name       string    `db:"name"`
	Password   string    `db:"password"`
	Points     int       `db:"points"`
	ReferrerID *int      `db:"referrer_id"`
	CreatedAt  time.Time `db:"created_at"`
}
