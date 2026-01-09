package model

import "time"

type Transaction struct {
	Hash        string `gorm:"primaryKey"`
	BlockNumber uint64 `gorm:"index"`
	From        string `gorm:"index"`
	To          string `gorm:"index"`
	Value       string
	Input       string
	TimeStamp   time.Time `gorm:"index"`
}
