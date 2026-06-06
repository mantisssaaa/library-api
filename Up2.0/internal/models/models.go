package models

import (
    "database/sql"
    "time"
)

type Book struct {
    ID     string `json:"id"`
    Title  string `json:"title"`
    Author string `json:"author"`
    ISBN   string `json:"isbn"`
    Year   int    `json:"year"`
    Status string `json:"status"`
}

type User struct {
    ID              string    `json:"id"`
    Name            string    `json:"name"`
    Email           string    `json:"email"`
    PasswordHash    string    `json:"-"`
    Role            string    `json:"role"`
    RegistrationDate time.Time `json:"registration_date"`
}

type Issue struct {
    ID        int            `json:"id"`
    BookID    string         `json:"book_id"`
    UserID    string         `json:"user_id"`
    IssueDate time.Time      `json:"issue_date"`
    DueDate   time.Time      `json:"due_date"`
    ReturnDate sql.NullTime  `json:"return_date"`
}
