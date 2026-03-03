package model
import "time"

type Payment struct {
	Id uint32 `json:"id"  gorm:type:"type:int unsigned;not null;primaryKey;autoIncrement"`
	Name string `json:"name"`
	Type string `json:"type"`
	PaymentTypeId int `json:"payment_type_id"`
	Logo string `json:"logo"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

}
type PaymentType struct {
	Id uint32  `json:"id"  gorm:"type:int unsigned;not null;primaryKey;autoIncrement"`
	Name string `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}