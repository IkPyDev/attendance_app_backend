package models

import "time"

type Attendance struct {
	ID       int64      `json:"id"`
	UserID   int64      `json:"user_id"`
	Date     string     `json:"date"`
	CheckIn  *time.Time `json:"check_in"`
	CheckOut *time.Time `json:"check_out"`
}
