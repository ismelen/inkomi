package models

type Profile struct {
	User      *User
	Providers []Provider
}
