package model

import "time"

type Category struct {
	Id uint32  `json:"id" gorm:"type:int unsigned;not null;primaryKey;autoIncrement"`
	Name string `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}