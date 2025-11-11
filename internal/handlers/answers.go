package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"question-answer.com/internal/models"
	"question-answer.com/internal/repositories"
)

type AnswerHandler interface {
	CreateAnswer(w http.ResponseWriter, r *http.Request)
	DeleteAnswer(w http.ResponseWriter, r *http.Request)
	GetAnswer(w http.ResponseWriter, r *http.Request)
}

type answerHandler struct {
	ar *repositories.AnswerRepo
}

func NewAnswerHandler(ar *repositories.AnswerRepo) *answerHandler {
	return &answerHandler{ar: ar}
}

func (ah *answerHandler) CreateAnswer(w http.ResponseWriter, r *http.Request) {
	var answer models.Answer

	if err := json.NewDecoder(r.Body).Decode(&answer); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if err := ah.ar.Create(&answer); err != nil {
		http.Error(w, "Failed to create answer", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(answer)
}

func (ah *answerHandler) DeleteAnswer(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "answerID")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid question ID", http.StatusBadRequest)
		return
	}

	if err := ah.ar.DeleteAnswerByID(id); err != nil {
		http.Error(w, "Failed to delete answer", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
}

func (ah *answerHandler) GetAnswer(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "answerID")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid question ID", http.StatusBadRequest)
		return
	}

	answer, err := ah.ar.GetAnswerByID(id)
	if err != nil {
		http.Error(w, "Failed to delete answer", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(*answer)
}
