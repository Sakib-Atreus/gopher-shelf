package services

import (
	"errors"

	"gorm.io/gorm"

	"github.com/sakib-atreus/gopher-shelf/models"
)

func CreateBook(db *gorm.DB, input models.Book) (*models.Book, error) {
	if err := db.Create(&input).Error; err != nil {
		return nil, errors.New("could not create book")
	}
	return &input, nil
}

func ListBooks(db *gorm.DB) ([]models.Book, error) {
	var books []models.Book
	if err := db.Find(&books).Error; err != nil {
		return nil, errors.New("could not fetch books")
	}
	return books, nil
}

func GetBook(db *gorm.DB, id string) (*models.Book, error) {
	var book models.Book
	if err := db.First(&book, id).Error; err != nil {
		return nil, errors.New("book not found")
	}
	return &book, nil
}

func UpdateBook(db *gorm.DB, id string, input models.Book) (*models.Book, error) {
	var book models.Book
	if err := db.First(&book, id).Error; err != nil {
		return nil, errors.New("book not found")
	}

	book.Title = input.Title
	book.Author = input.Author
	book.Description = input.Description

	if err := db.Save(&book).Error; err != nil {
		return nil, errors.New("could not update book")
	}
	return &book, nil
}

func DeleteBook(db *gorm.DB, id string) error {
	if err := db.Delete(&models.Book{}, id).Error; err != nil {
		return errors.New("could not delete book")
	}
	return nil
}
