package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"question-answer.com/internal/handlers"
	"question-answer.com/internal/models"
)

type mockQuestionService struct {
	mock.Mock
}

func (m *mockQuestionService) Create(question *models.Question) error {
	args := m.Called(question)
	return args.Error(0)
}

func (m *mockQuestionService) GetAll() ([]models.Question, error) {
	args := m.Called()
	return args.Get(0).([]models.Question), args.Error(1)
}

func (m *mockQuestionService) GetWithAnswer(id int) (models.Question, []models.Answer, error) {
	args := m.Called(id)
	return args.Get(0).(models.Question), args.Get(1).([]models.Answer), args.Error(2)
}

func (m *mockQuestionService) DeleteByID(id int) error {
	args := m.Called(id)
	return args.Error(0)
}

func TestCreateQuestion(t *testing.T) {
	mockService := new(mockQuestionService)

	handler := handlers.NewQuestionHandler(mockService)

	question := models.Question{Text: "Test question"}
	mockService.On("Create", mock.AnythingOfType("*models.Question")).Return(nil)

	body, _ := json.Marshal(question)
	req := httptest.NewRequest(http.MethodPost, "/questions", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.CreateQuestion(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	mockService.AssertExpectations(t)
}
