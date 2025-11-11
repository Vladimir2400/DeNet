package domain

import "time"

const (
	TaskReferral = "referral"
	TaskTelegram = "telegram"
	TaskReview   = "review"
)

var TaskRewards = map[string]int{
	TaskReferral: 25,
	TaskTelegram: 50,
	TaskReview:   100,
}

type Task struct {
	ID        int       `db:"id"`
	Type      string    `db:"type"`
	Name      string    `db:"name"`
	Reward    int       `db:"reward"`
	CreatedAt time.Time `db:"created_at"`
}

type UserTask struct {
	ID          int       `db:"id"`
	UserID      int       `db:"user_id"`
	TaskID      int       `db:"task_id"`
	CompletedAt time.Time `db:"completed_at"`
}
