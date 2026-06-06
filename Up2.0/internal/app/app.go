package app

import (
    "database/sql"

    "log/slog"
    "net/http"

    "github.com/go-chi/chi/v5"
)

type App struct {
    DB     *sql.DB
    Logger *slog.Logger
}

func NewApp(db *sql.DB, logger *slog.Logger) *App {
    return &App{DB: db, Logger: logger}
}

func (a *App) Routes() http.Handler {
    r := chi.NewRouter()
    r.Post("/login", a.Login)
    r.Route("/books", func(r chi.Router) {
        r.Get("/", a.ListBooks)
        r.Post("/", a.AuthMiddleware(a.AdminOnly(a.CreateBook)))
        r.Get("/{id}", a.GetBook)
        r.Put("/{id}", a.AuthMiddleware(a.AdminOnly(a.UpdateBook)))
    })
    r.Route("/users", func(r chi.Router) {
        r.Post("/", a.AuthMiddleware(a.AdminOnly(a.CreateUser)))
        r.Get("/{id}/books", a.AuthMiddleware(a.UserOrAdmin(a.GetUserBooks)))
    })
    r.Post("/issues", a.AuthMiddleware(a.IssueBook))
    r.Post("/returns", a.AuthMiddleware(a.ReturnBook))
    return r
}