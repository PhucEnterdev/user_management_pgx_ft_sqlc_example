package models

type User struct {
	ID    int    `json:"user_id" gorm:"column:user_id;primaryKey"`
	Name  string `json:"name"`
	Email string `json:"email"`
}
