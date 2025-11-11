package services

import (
	"errors"

	"question-answer.com/internal/models"
	"question-answer.com/internal/repositories"
)

type AnswerService struct {
	ar *repositories.AnswerRepo
	qr *repositories.QuestionRepo
}

var (
	ErrQuestionNotFound = errors.New("question not found")
	ErrInvalidData      = errors.New("invalid data")
)

func NewAnswerService(ar *repositories.AnswerRepo, qr *repositories.QuestionRepo) *AnswerService {
	return &AnswerService{
		ar: ar,
		qr: qr,
	}
}

func (as *AnswerService) Create(answer *models.Answer) error {
	if answer.Text == "" {
		return ErrInvalidData
	}
	if _, err := as.qr.GetByID(answer.QuestionID); err != nil {
		return err
	}
	return as.ar.Create(answer)
}

func (as *AnswerService) GetByID(id int) (*models.Answer, error) {
	return as.ar.GetByID(id)
}

func (as *AnswerService) DeleteByID(id int) error {
	return as.ar.DeleteByID(id)
}
