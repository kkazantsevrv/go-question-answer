package services

import (
	"question-answer.com/internal/models"
	"question-answer.com/internal/repositories"
)

type QuestionService struct {
	ar *repositories.AnswerRepo
	qr *repositories.QuestionRepo
}

func NewQuestionService(ar *repositories.AnswerRepo, qr *repositories.QuestionRepo) *QuestionService {
	return &QuestionService{
		ar: ar,
		qr: qr,
	}
}

func (qs *QuestionService) Create(question *models.Question) error {
	if question.Text == "" {
		return ErrInvalidData
	}
	return qs.qr.Create(question)
}

func (qs *QuestionService) GetAll() ([]models.Question, error) {
	return qs.qr.GetAll()
}

func (qs *QuestionService) GetWithAnswer(id int) (models.Question, []models.Answer, error) {
	question, err := qs.qr.GetByID(id)
	if err != nil {
		return models.Question{}, nil, err
	}

	answers, err := qs.ar.GetByQuestionID(id)
	if err != nil {
		return models.Question{}, nil, err
	}
	return *question, answers, nil
}

func (qs *QuestionService) DeleteByID(id int) error {
	return qs.qr.DeleteByID(id)
}
