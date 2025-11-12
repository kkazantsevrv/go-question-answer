package services

import "question-answer.com/internal/models"

type QuestionServicer interface {
	Create(question *models.Question) error
	GetAll() ([]models.Question, error)
	GetWithAnswer(id int) (models.Question, []models.Answer, error)
	DeleteByID(id int) error
}

type AnswerServicer interface {
	Create(answer *models.Answer) error
	GetByID(id int) (*models.Answer, error)
	DeleteByID(id int) error
}
