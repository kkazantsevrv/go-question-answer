package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"question-answer.com/internal/models"
	"question-answer.com/internal/services"
)

type QuestionHandler struct {
	qs services.QuestionServicer
}

func NewQuestionHandler(qs services.QuestionServicer) *QuestionHandler {
	return &QuestionHandler{qs: qs}
}

func (qh *QuestionHandler) ListQuestions(w http.ResponseWriter, r *http.Request) {
	allQuestions, err := qh.qs.GetAll()
	if err != nil {
		slog.Error("failed to fetch questions", "err", err)
		http.Error(w, "failed to fetch questions", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(allQuestions)
}

func (qh *QuestionHandler) CreateQuestion(w http.ResponseWriter, r *http.Request) {
	var question models.Question
	json.NewDecoder(r.Body).Decode(&question)

	if err := qh.qs.Create(&question); err != nil {
		slog.Error("failed to create question", "err", err)
		http.Error(w, "failed to create question", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(question)
	slog.Info("Created question", "id", question.ID)
}

func (qh *QuestionHandler) GetQuestionWithAnswers(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "questionID")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		slog.Error("invalid question id", "err", err)
		http.Error(w, "invalid question id", http.StatusBadRequest)
		return
	}

	question, answers, err := qh.qs.GetWithAnswer(id)
	if err != nil {
		slog.Error("failed to fetch question with answers", "err", err)
		http.Error(w, "failed to fetch questions with answers", http.StatusBadRequest)
		return
	}

	resp := struct {
		Question models.Question `json:"question"`
		Answers  []models.Answer `json:"answers"`
	}{
		Question: question,
		Answers:  answers,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (qh *QuestionHandler) DeleteQuestion(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "questionID")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		slog.Error("invalid question id", "err", err)
		http.Error(w, "invalid question id", http.StatusBadRequest)
		return
	}

	if err := qh.qs.DeleteByID(id); err != nil {
		slog.Error("failed to delete answer", "err", err)
		http.Error(w, "failed to delete answer", http.StatusBadRequest)
		return
	}
}
