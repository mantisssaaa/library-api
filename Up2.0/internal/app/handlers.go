package app

import (
    "database/sql"
    "encoding/json"
    "errors"
    "fmt"
    "net/http"
    "os"
    "strings"
    "time"
    "context"

    "github.com/golang-jwt/jwt"
    "github.com/go-chi/chi/v5"
    "github.com/google/uuid"
    "golang.org/x/crypto/bcrypt"

    "github.com/example/library/internal/models"
)

var jwtKey = []byte("secret")

func init() {
    if s := os.Getenv("JWT_SECRET"); s != "" {
        jwtKey = []byte(s)
    }
}

func RunMigrations(db *sql.DB) error {
    b, err := os.ReadFile("migrations/schema.sql")
    if err != nil {
        return err
    }
    _, err = db.Exec(string(b))
    return err
}

func (a *App) json(w http.ResponseWriter, v interface{}, code int) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(code)
    _ = json.NewEncoder(w).Encode(v)
}

func (a *App) Login(w http.ResponseWriter, r *http.Request) {
    var cred struct{ Email, Password string }
    _ = json.NewDecoder(r.Body).Decode(&cred)
    var u models.User
    row := a.DB.QueryRow("select id,name,email,password_hash,role,registration_date from users where email = ?", cred.Email)
    var reg string
    if err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &reg); err != nil {
        a.json(w, map[string]string{"error": "invalid"}, http.StatusUnauthorized)
        return
    }
    if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(cred.Password)) != nil {
        a.json(w, map[string]string{"error": "invalid"}, http.StatusUnauthorized)
        return
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": u.ID, "role": u.Role, "exp": time.Now().Add(24 * time.Hour).Unix()})
    ts, _ := token.SignedString(jwtKey)
    a.json(w, map[string]string{"token": ts}, http.StatusOK)
}

func (a *App) ListBooks(w http.ResponseWriter, r *http.Request) {
    q := r.URL.Query()
    author := q.Get("author")
    status := q.Get("status")
    page := 1
    limit := 50
    rows, err := a.DB.Query("select id,title,author,isbn,year,status from books where (? = '' or author = ?) and (? = '' or status = ?) limit ? offset ?", author, author, status, status, limit, (page-1)*limit)
    if err != nil {
        a.json(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
        return
    }
    defer rows.Close()
    res := make([]models.Book, 0)
    for rows.Next() {
        var b models.Book
        _ = rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Year, &b.Status)
        res = append(res, b)
    }
    a.json(w, res, http.StatusOK)
}

func (a *App) CreateBook(w http.ResponseWriter, r *http.Request) {
    var b models.Book
    _ = json.NewDecoder(r.Body).Decode(&b)
    b.ID = uuid.NewString()
    if b.Status == "" {
        b.Status = "Available"
    }
    _, err := a.DB.Exec("insert into books(id,title,author,isbn,year,status) values(?,?,?,?,?,?)", b.ID, b.Title, b.Author, b.ISBN, b.Year, b.Status)
    if err != nil {
        a.json(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
        return
    }
    a.json(w, b, http.StatusCreated)
}

func (a *App) GetBook(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")
    var b models.Book
    if err := a.DB.QueryRow("select id,title,author,isbn,year,status from books where id = ?", id).Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Year, &b.Status); err != nil {
        a.json(w, map[string]string{"error": "not found"}, http.StatusNotFound)
        return
    }
    a.json(w, b, http.StatusOK)
}

func (a *App) UpdateBook(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")
    var b models.Book
    _ = json.NewDecoder(r.Body).Decode(&b)
    _, err := a.DB.Exec("update books set title=?,author=?,isbn=?,year=?,status=? where id=?", b.Title, b.Author, b.ISBN, b.Year, b.Status, id)
    if err != nil {
        a.json(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
        return
    }
    a.json(w, map[string]string{"ok": "updated"}, http.StatusOK)
}

func (a *App) CreateUser(w http.ResponseWriter, r *http.Request) {
    var u struct{ Name, Email, Password, Role string }
    _ = json.NewDecoder(r.Body).Decode(&u)
    id := uuid.NewString()
    hash, _ := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
    if u.Role == "" { u.Role = "user" }
    _, err := a.DB.Exec("insert into users(id,name,email,password_hash,role,registration_date) values(?,?,?,?,?,?)", id, u.Name, u.Email, string(hash), u.Role, time.Now().Format(time.RFC3339))
    if err != nil {
        a.json(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
        return
    }
    a.json(w, map[string]string{"id": id}, http.StatusCreated)
}

func (a *App) GetUserBooks(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")
    rows, err := a.DB.Query("select b.id,b.title,b.author,b.isbn,b.year,b.status from issues i join books b on i.book_id = b.id where i.user_id = ? and i.return_date is null", id)
    if err != nil {
        a.json(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
        return
    }
    defer rows.Close()
    var res []models.Book
    for rows.Next() {
        var b models.Book
        _ = rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Year, &b.Status)
        res = append(res, b)
    }
    a.json(w, res, http.StatusOK)
}

func (a *App) IssueBook(w http.ResponseWriter, r *http.Request) {
    var req struct{ BookID, UserID string }
    _ = json.NewDecoder(r.Body).Decode(&req)
    tx, err := a.DB.Begin()
    if err != nil { a.json(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError); return }
    defer tx.Rollback()
    var status string
    if err := tx.QueryRow("select status from books where id = ?", req.BookID).Scan(&status); err != nil { a.json(w, map[string]string{"error": "book not found"}, http.StatusBadRequest); return }
    if status != "Available" { a.json(w, map[string]string{"error": "not available"}, http.StatusBadRequest); return }
    now := time.Now()
    due := now.Add(14 * 24 * time.Hour)
    res, err := tx.Exec("insert into issues(book_id,user_id,issue_date,due_date) values(?,?,?,?)", req.BookID, req.UserID, now.Format(time.RFC3339), due.Format(time.RFC3339))
    if err != nil { a.json(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError); return }
    _, err = tx.Exec("update books set status = 'Issued' where id = ?", req.BookID)
    if err != nil { a.json(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError); return }
    tx.Commit()
    id, _ := res.LastInsertId()
    a.json(w, map[string]any{"issue_id": id, "due": due}, http.StatusCreated)
}

func (a *App) ReturnBook(w http.ResponseWriter, r *http.Request) {
    var req struct{ IssueID int }
    _ = json.NewDecoder(r.Body).Decode(&req)
    tx, err := a.DB.Begin()
    if err != nil { a.json(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError); return }
    defer tx.Rollback()
    var bookID string
    if err := tx.QueryRow("select book_id from issues where id = ?", req.IssueID).Scan(&bookID); err != nil { a.json(w, map[string]string{"error": "issue not found"}, http.StatusBadRequest); return }
    now := time.Now()
    _, err = tx.Exec("update issues set return_date = ? where id = ?", now.Format(time.RFC3339), req.IssueID)
    if err != nil { a.json(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError); return }
    _, err = tx.Exec("update books set status = 'Available' where id = ?", bookID)
    if err != nil { a.json(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError); return }
    tx.Commit()
    a.json(w, map[string]string{"ok": "returned"}, http.StatusOK)
}

func (a *App) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        h := r.Header.Get("Authorization")
        if h == "" { a.json(w, map[string]string{"error": "unauth"}, http.StatusUnauthorized); return }
        parts := strings.SplitN(h, " ", 2)
        if len(parts) != 2 { a.json(w, map[string]string{"error": "unauth"}, http.StatusUnauthorized); return }
        tok := parts[1]
        token, err := jwt.Parse(tok, func(t *jwt.Token) (interface{}, error) { return jwtKey, nil })
        if err != nil || !token.Valid { a.json(w, map[string]string{"error": "unauth"}, http.StatusUnauthorized); return }
        claims, ok := token.Claims.(jwt.MapClaims)
        if !ok { a.json(w, map[string]string{"error": "unauth"}, http.StatusUnauthorized); return }
        ctx := r.Context()
        ctx = contextWithUser(ctx, fmt.Sprint(claims["sub"]), fmt.Sprint(claims["role"]))
        next.ServeHTTP(w, r.WithContext(ctx))
    }
}

type ctxKey struct{}

func contextWithUser(ctx context.Context, id, role string) context.Context {
    return context.WithValue(ctx, ctxKey{}, map[string]string{"id": id, "role": role})
}

func userFromContext(r *http.Request) (string, string, error) {
    v := r.Context().Value(ctxKey{})
    if v == nil { return "", "", errors.New("no") }
    m, ok := v.(map[string]string)
    if !ok { return "", "", errors.New("no") }
    return m["id"], m["role"], nil
}

func (a *App) AdminOnly(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        _, role, err := userFromContext(r)
        if err != nil || role != "admin" { a.json(w, map[string]string{"error": "forbidden"}, http.StatusForbidden); return }
        next.ServeHTTP(w, r)
    }
}

func (a *App) UserOrAdmin(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        uid, role, err := userFromContext(r)
        if err != nil { a.json(w, map[string]string{"error": "unauth"}, http.StatusUnauthorized); return }
        if role == "admin" { next.ServeHTTP(w, r); return }
        if chi.URLParam(r, "id") != uid { a.json(w, map[string]string{"error": "forbidden"}, http.StatusForbidden); return }
        next.ServeHTTP(w, r)
    }
}
