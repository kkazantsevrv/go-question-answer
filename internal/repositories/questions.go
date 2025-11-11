package repositories

import (
	"gorm.io/gorm"
	"question-answer.com/internal/models"
)

type QuestionRepo struct {
	db *gorm.DB
}

func NewQuestionRepo(db *gorm.DB) *QuestionRepo {
	return &QuestionRepo{db: db}
}

func (q *QuestionRepo) Create(question *models.Question) error {
	return q.db.Create(question).Error
}

func (q *QuestionRepo) GetAll() ([]models.Question, error) {
	var questions []models.Question
	err := q.db.Find(&questions).Error
	return questions, err
}

func (q *QuestionRepo) GetByID(id int) (*models.Question, error) {
	var question models.Question
	err := q.db.First(&question, id).Error
	return &question, err
}

func (q *QuestionRepo) DeleteQuestionByID(id int) error {
	return q.db.Delete(&models.Question{}, id).Error
}
