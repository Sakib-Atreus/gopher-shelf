package services

import (
	"errors"
	"os"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/sakib-atreus/gopher-shelf/models"
	"github.com/sakib-atreus/gopher-shelf/utils"
)

func RegisterUser(db *gorm.DB, input models.RegisterInput) (*models.User, error) {
	role := input.Role
	if role == "" {
		role = "user"
	}

	if role == "admin" && os.Getenv("ALLOW_ADMIN_REG") != "true" {
		return nil, errors.New("admin registration disabled")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	user := &models.User{
		Email:    input.Email,
		Password: string(hashed),
		Role:     role,
	}

	if err := db.Create(user).Error; err != nil {
		return nil, errors.New("email exists or invalid data")
	}

	return user, nil
}

func LoginUser(db *gorm.DB, input models.LoginInput) (string, error) {
	var user models.User
	if err := db.Where("email = ?", input.Email).First(&user).Error; err != nil {
		return "", errors.New("invalid credentials")
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)) != nil {
		return "", errors.New("invalid credentials")
	}

	token, err := utils.CreateToken(user.ID, user.Email, user.Role)
	if err != nil {
		return "", errors.New("failed to generate token")
	}

	return token, nil
}
