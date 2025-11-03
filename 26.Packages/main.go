package main

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/yash4421/Complete-Go-Course/26.Packages/auth"
	"github.com/yash4421/Complete-Go-Course/26.Packages/user"
)

func main() {
	auth.LoginWithCredentials("yash1234", "secret")
	session := auth.GetSession()
	fmt.Println(session)
	user := user.User{
		Email: "user@gmail.com",
		Name:  "John Doe",
	}
	// fmt.Println(user.Email, user.Name)
	color.Red(user.Email)
	color.Green(user.Name)
}
