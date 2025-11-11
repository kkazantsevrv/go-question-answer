package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"question-answer.com/internal/handlers"
	"question-answer.com/internal/repositories"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=postgres dbname=qa_db port=5432 sslmode=disable"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		slog.Error("failed to connect database", "err", err)
		os.Exit(1)
	}

	questionRepo := repositories.NewQuestionRepo(db)
	answerRepo := repositories.NewAnswerRepo(db)

	questionHanlder := handlers.NewQuestionHandler(questionRepo)
	answerHandler := handlers.NewAnswerHandler(answerRepo)

	r := chi.NewRouter()

	r.Route("/questions", func(r chi.Router) {
		r.Get("/", questionHanlder.ListQuestions)
		r.Post("/", questionHanlder.CreateQuestions)

		r.Route("/{questionID}", func(r chi.Router) {
			r.Get("/", questionHanlder.GetQuestionWithAnswers)
			r.Delete("/", questionHanlder.DeleteQuestion)
		})
	})

	r.Route("/questions/{questionID}/answers", func(r chi.Router) {
		r.Post("/", answerHandler.CreateAnswer)
	})
	r.Route("/answers/{answerID}", func(r chi.Router) {
		r.Get("/", answerHandler.GetAnswer)
		r.Delete("/", answerHandler.DeleteAnswer)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	slog.Info(fmt.Sprintf("Server starting on :%s", port))
	if err := http.ListenAndServe(":"+port, r); err != nil {
		slog.Error("error running server", "err", err)
		os.Exit(1)
	}
}
