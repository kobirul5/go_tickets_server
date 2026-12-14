package user

import (
	"golang.org/x/crypto/bcrypt"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name     string `json:"name"  gorm:"type:varchar(100);not null"`
	Email    string `json:"email"  gorm:"type:varchar(300);not null;uniqueIndex"`
	Phone    string `json:"phone" gorm:"type:varchar(11);not null;uniqueIndex"`
	Password string `json:"password" gorm:"type:varchar(255);not null"`
}

// has password method to check if the password is correct
func (u *User) hasPassword(password string) error {

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		return err
	}

	u.Password = string(hash)
	return nil

}

func (u *User) checkPassword(password string) error {
	return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
}
