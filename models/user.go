package models

import (
	"errors"

	"github.com/mahipalpanwar-7/RestAPI/db"
	"github.com/mahipalpanwar-7/RestAPI/utils"
)

type User struct {
	ID       int64  `json:"-"` // Ignored in JSON binding
	Email    string `json:"Email" binding:"required"`
	Password string `json:"Password" binding:"required"`
}

func (u *User) Save() error {
	query := "insert into users (email,password) values(?,?)"
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	// using hashed password

	hashedPassword, err := utils.HashPassword(u.Password)
	if err != nil {
		return err
	}
	result, err := stmt.Exec(u.Email, hashedPassword) // otherwise u.password
	if err != nil {
		return err
	}
	userId, err := result.LastInsertId()
	u.ID = userId
	return err
}

func (u *User) ValidateCredentials() error {
	query := "select id,password from users where email= ?"
	row := db.DB.QueryRow(query, u.Email)

	var retrivedPassword string
	err := row.Scan(&u.ID, &retrivedPassword)
	if err != nil {
		return errors.New("inalvid credentials")
	}

	passwordIsValid := utils.CheckPasswordHash(u.Password, retrivedPassword)
	if !passwordIsValid {
		return errors.New("invalid userCredentials")
	}
	return nil
}
