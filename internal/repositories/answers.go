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

func (a *AnswerRepo) GetByID(id int) (*models.Answer, error) {
	var answer models.Answer
	err := a.db.First(&answer, id).Error
	return &answer, err
}

func (a *AnswerRepo) DeleteByID(id int) error {
	return a.db.Delete(&models.Answer{}, id).Error
}

func (a *AnswerRepo) GetByQuestionID(questionID int) ([]models.Answer, error) {
	var answers []models.Answer
	err := a.db.Where("question_id = ?", questionID).Find(&answers).Error
	return answers, err
}
