package schemas

import ("gorm.io/gorm")

type Opening struct {
	gorm.Model
	Title string
	Company string 
	Location string 
	Remote bool 
	Link string 
	Salary int64 
	Requirements string 
}