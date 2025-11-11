package repositories

import (
	"gorm.io/gorm"
	"question-answer.com/internal/models"
)

type AnswerRepo struct {
	db *gorm.DB
}

func NewAnswerRepo(db *gorm.DB) *AnswerRepo {
	return &AnswerRepo{db: db}
}

func (a *AnswerRepo) Create(answer *models.Answer) error {
	return a.db.Create(answer).Error
}

func (a *AnswerRepo) GetAnswerByID(id int) (*models.Answer, error) {
	var answer models.Answer
	if err := a.db.First(&answer, id).Error; err != nil {
		return nil, err
	}
	return &answer, nil
}

func (a *AnswerRepo) DeleteAnswerByID(id int) error {
	if err := a.db.Delete(&models.Answer{}, id).Error; err != nil {
		return err
	}
	return nil
}
