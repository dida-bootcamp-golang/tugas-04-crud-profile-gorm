package postgres

import "time"

type Profile struct {
	Id        int64     `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	Name      string    `json:"name" gorm:"column:name;type:varchar(255);not null"`
	Email     string    `json:"email" gorm:"column:email;type:varchar(255);not null"`
	Phone     string    `json:"phone" gorm:"column:phone;type:varchar(20)"`
	Address   string    `json:"address" gorm:"column:address;type:text"`
	Gender    string    `json:"gender" gorm:"column:gender;type:varchar(1)"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}

func (Profile) TableName() string {
	return "profile"
}
