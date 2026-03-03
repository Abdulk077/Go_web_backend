package model

import "time"

type Product struct{
	ID uint32 `json:"id" gorm:"type:int unsigned;not null;primaryKey;autoIncrement"`
	Sku string `json:"Sku"`
	Name string `json:"Name"`
	Stock int `json:"Stock"`
	Price int `json:"Price"`
	Image string `json:"Image"`
	TotalFinalPrice int `json:"total_final_price"`
	TotalNormalPrice int `json:"total_normal_price"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	CategoryId int `json:"category_id"`
	DiscountId int `json:"discount_id"`


}