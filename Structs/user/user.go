package user

import (
	"errors"
	"fmt"
	"time"
)

type User struct {
	// for fields to be accessible, start with caps
	firstName string
	lastName  string
	birthDate string
	createdAt time.Time
}

// inheritance - through embedding not through extension
type Admin struct {
	email    string
	password string
	// struct embedding
	// first approach allows for direct property and func access `admin.func`
	User
	// or (private)
	//user User
	// or (public)
	//User User
	// Last 2 approaches require access through `admin.user.func`
}

func (u User) PrintUserData() {
	//func printUserData(u *user) {
	// In Go, you do not need to dereference pointers to Structs
	//fmt.Println((*u).firstName + " " + u.lastName + " " + (*u).birthDate)
	fmt.Println(u.firstName + " " + u.lastName + " " + u.birthDate)
}

func (u *User) ClearUserName() {
	u.firstName = ""
	u.lastName = ""
}

func NewAdmin(email string, password string) *Admin {
	return &Admin{
		email:    email,
		password: password,
		User: User{
			firstName: "ADMIN",
			lastName:  "ADMIN",
			birthDate: "--------",
			createdAt: time.Time{},
		},
	}
}

func New(firstName, lastname, birthdate string) (*User, error) {
	if firstName == "" || lastname == "" || birthdate == "" {
		return nil, errors.New("all parameters are required")
	}
	return &User{
		firstName: firstName,
		lastName:  lastname,
		birthDate: birthdate,
		createdAt: time.Now(),
	}, nil
}
