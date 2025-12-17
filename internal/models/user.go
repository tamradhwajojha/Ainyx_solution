package models

import "time"

// User represents the user model as exposed by the service/handler layer.
type User struct {
	ID   int64     `json:"id"`
	Name string    `json:"name"`
	Dob  time.Time `json:"dob"`
	Age  int       `json:"age,omitempty"`
}





