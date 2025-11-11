package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"question-answer.com/internal/models"
	"question-answer.com/internal/repositories"
)

type QuestionHandler interface {
	ListQuestions(w http.ResponseWriter, r *http.Request)
	CreateQuestions(w http.ResponseWriter, r *http.Request)
	GetQuestionWithAnswers(w http.ResponseWriter, r *http.Request)
	DeleteQuestion(w http.ResponseWriter, r *http.Request)
}

type questionHandler struct {
	qr *repositories.QuestionRepo
}

func NewQuestionHandler(qr *repositories.QuestionRepo) *questionHandler {
	return &questionHandler{qr: qr}
}

func (qh *questionHandler) ListQuestions(w http.ResponseWriter, r *http.Request) {
	listQuestions, err := qh.qr.GetAll()

	if err != nil {
		http.Error(w, "Failed to fetch question", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(listQuestions)
}

func (qh *questionHandler) CreateQuestions(w http.ResponseWriter, r *http.Request) {
	var question models.Question

	if err := json.NewDecoder(r.Body).Decode(&question); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if err := qh.qr.Create(&question); err != nil {
		http.Error(w, "Failed to create question", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(question)
}

func (qh *questionHandler) GetQuestionWithAnswers(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "questionID")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid question ID", http.StatusBadRequest)
		return
	}

	question, answers, err := qh.qr.GetAnswerByQuestionID(id)
	if err != nil {
		http.Error(w, "Failed to fetch answers", http.StatusInternalServerError)
		return
	}

	response := struct {
		Question models.Question `json:"question"`
		Answers  []models.Answer `json:"answers"`
	}{
		Question: question,
		Answers:  answers,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (qh *questionHandler) DeleteQuestion(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "questionID")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid question ID", http.StatusBadRequest)
		return
	}

	if err = qh.qr.DeleteQuestionByID(id); err != nil {
		http.Error(w, "Failed to delete question", http.StatusInternalServerError)
		return
	}
}
