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
	"question-answer.com/internal/services"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=mart2011 dbname=qa_db port=5432 sslmode=disable"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		slog.Error("failed to connect database", "err", err)
		os.Exit(1)
	}

	questionRepo := repositories.NewQuestionRepo(db)
	answerRepo := repositories.NewAnswerRepo(db)

	questionService := services.NewQuestionService(answerRepo, questionRepo)
	answerService := services.NewAnswerService(answerRepo, questionRepo)

	questionHanlder := handlers.NewQuestionHandler(*questionService)
	answerHandler := handlers.NewAnswerHandler(*answerService)

	r := chi.NewRouter()

	r.Route("/questions", func(r chi.Router) {
		r.Get("/", questionHanlder.ListQuestions)
		r.Post("/", questionHanlder.CreateQuestion)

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
	slog.Info(fmt.Sprintf("server starting on :%s", port))
	if err := http.ListenAndServe(":"+port, r); err != nil {
		slog.Error("error running server", "err", err)
		os.Exit(1)
	}
}
