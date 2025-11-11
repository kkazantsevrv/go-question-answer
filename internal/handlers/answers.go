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

type AnswerHandler struct {
	as *services.AnswerService
}

func NewAnswerHandler(as *services.AnswerService) *AnswerHandler {
	return &AnswerHandler{as: as}
}

func (ah *AnswerHandler) CreateAnswer(w http.ResponseWriter, r *http.Request) {
	questionIDStr := chi.URLParam(r, "questionID")
	questionID, err := strconv.Atoi(questionIDStr)
	if err != nil {
		slog.Error("invalid question id", "err", err)
		http.Error(w, "invalid question id", http.StatusBadRequest)
		return
	}

	var req struct {
		UserID string `json:"user_id"`
		Text   string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("invalid JSON", "err", err)
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	answer := models.Answer{
		QuestionID: questionID,
		UserID:     req.UserID,
		Text:       req.Text,
	}
	if err = ah.as.Create(&answer); err != nil {
		slog.Error("failed to create answer", "err", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(answer)
	slog.Info("created answer", "id", answer.ID)
}

func (ah *AnswerHandler) GetAnswer(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "answerID")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		slog.Error("invalid answer ID", "err", err)
		http.Error(w, "invalid answer ID", http.StatusBadRequest)
		return
	}

	answer, err := ah.as.GetByID(id)
	if err != nil {
		slog.Error("failed to get answer", "err", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(answer)
}

func (ah *AnswerHandler) DeleteAnswer(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "answerID")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		slog.Error("invalid answer ID", "err", err)
		http.Error(w, "invalid answer ID", http.StatusBadRequest)
		return
	}

	if err = ah.as.DeleteByID(id); err != nil {
		slog.Error("failed to delete answer", "err", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	slog.Info("deleted answer", "id", id)
}
