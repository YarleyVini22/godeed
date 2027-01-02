package handler

import "fmt"


func errParamRequired(name, typ string) error {
	return fmt.Errorf("param: %s (type: %s) is required", name, typ)
}

//Create Opening Request
type CreateOpeningRequest struct {
	Title        string    `json:"title"`
	Company      string    `json:"company"`
	Location     string    `json:"location"`
	Remote       *bool     `json:"remote"`
	Link         string    `json:"link"`
	Salary       int64     `json:"salary"`
	Requirements string    `json:"requirements"`

}

func (r *CreateOpeningRequest) Validate() error {
	if r.Title == "" && r.Company == "" && r.Location == "" && r.Remote == nil && r.Link == "" && r.Salary <= 0 && r.Requirements == "" {
		return fmt.Errorf("request body is empty or malformat")
	}
	if r.Title == "" {
		return errParamRequired("title", "string")
	}
	if r.Company == "" {
		return errParamRequired("company", "string")
	}
	if r.Location == "" {
		return errParamRequired("location", "string")
	}
	if r.Remote == nil {
		return errParamRequired("remote", "bool")
	}
	if r.Link == "" {
		return errParamRequired("link", "string")
	}
	if r.Salary <= 0 {
		return errParamRequired("salary", "int64")
	}
	if r.Requirements == "" {
		return errParamRequired("requirements", "string")
	}
 	
	return nil
}