package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"question-answer.com/internal/handlers"
	"question-answer.com/internal/models"
)

type mockAnswerService struct {
	mock.Mock
}

func (m *mockAnswerService) Create(answer *models.Answer) error {
	args := m.Called(answer)
	return args.Error(0)
}

func (m *mockAnswerService) GetByID(id int) (*models.Answer, error) {
	args := m.Called(id)
	return args.Get(0).(*models.Answer), args.Error(1)
}

func (m *mockAnswerService) DeleteByID(id int) error {
	args := m.Called(id)
	return args.Error(0)
}

func TestCreateAnswer(t *testing.T) {
	mockService := new(mockAnswerService)
	handler := handlers.NewAnswerHandler(mockService)

	reqBody := struct {
		UserID string `json:"user_id"`
		Text   string `json:"text"`
	}{
		UserID: "123e4567-e89b-12d3-a456-426614174000",
		Text:   "Test answer",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/questions/1/answers", bytes.NewReader(body))

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("questionID", "1")

	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	mockService.On("Create", mock.MatchedBy(func(a *models.Answer) bool {
		return a.QuestionID == 1 &&
			a.UserID == "123e4567-e89b-12d3-a456-426614174000" &&
			a.Text == "Test answer"
	})).Return(nil)

	w := httptest.NewRecorder()
	handler.CreateAnswer(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	mockService.AssertExpectations(t)
}
