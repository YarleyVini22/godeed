package schemas

import ("gorm.io/gorm")

type Opening struct {
	gorm.Model
	Title string `json:"title"`
	Company string `json:"company"`
	Location string `json:"location"`
	Remote bool `json:"remote"`
	Link string `json:"link"`
	Salary int64 `json:"salary"`
	Requirements string `json:"requirements"`
}