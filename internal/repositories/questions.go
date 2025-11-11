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

func (q *QuestionRepo) GetAnswerByQuestionID(id int) (models.Question, []models.Answer, error) {
	var question models.Question
	if err := q.db.First(&question, id).Error; err != nil {
		return models.Question{}, nil, err
	}

	var answers []models.Answer
	if err := q.db.Where("question_id = ?", id).Find(&answers).Error; err != nil {
		return models.Question{}, nil, err
	}
	return question, answers, nil
}

func (q *QuestionRepo) DeleteQuestionByID(id int) error {
	if err := q.db.Delete(&models.Question{}, id).Error; err != nil {
		return err
	}
	return nil
}
