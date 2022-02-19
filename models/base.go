package models

type ID int64

type BaseModel struct {
	Id ID `json:"id"`
}
