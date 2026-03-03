package model

import "time"

type Discount struct {
	Id uint32 `json:"id"  gorm:"type:int unsigned;not null;primaryKey;autoIncrement"`
	Qty int `json:"qty"`
	Type string `json:"type"`
	Result int `json:"result"`
	ExpiredAt time.Time `json:"expired_at"`
	ExpiredAtFormat string `json:"expired_at_format"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

}