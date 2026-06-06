package main

import (
    "context"
    "database/sql"
    "log/slog"
    "net/http"
    "os"
    "time"

    _ "modernc.org/sqlite"
    "github.com/go-chi/chi/v5"
    apppkg "github.com/example/library/internal/app"
    "golang.org/x/crypto/bcrypt"
    "github.com/google/uuid"
)

func main() {
    logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    dsn := os.Getenv("DATABASE_URL")
    if dsn == "" {
        dsn = "file:library.db?_foreign_keys=1"
    }
    db, err := sql.Open("sqlite", dsn)
    if err != nil {
        logger.Error("db open", "error", err)
        os.Exit(1)
    }
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := db.PingContext(ctx); err != nil {
        logger.Error("db ping", "error", err)
        os.Exit(1)
    }
    if err := apppkg.RunMigrations(db); err != nil {
        logger.Error("migrations", "error", err)
        os.Exit(1)
    }
    adminEmail := os.Getenv("ADMIN_EMAIL")
    adminPass := os.Getenv("ADMIN_PASSWORD")
    if adminEmail != "" && adminPass != "" {
        var exists int
        _ = db.QueryRow("select count(1) from users where email = ?", adminEmail).Scan(&exists)
        if exists == 0 {
            hash, _ := bcrypt.GenerateFromPassword([]byte(adminPass), bcrypt.DefaultCost)
            id := uuid.NewString()
            db.Exec("insert into users(id,name,email,password_hash,role,registration_date) values(?,?,?,?,?,?)", id, "admin", adminEmail, string(hash), "admin", time.Now().Format(time.RFC3339))
        }
    }
    app := apppkg.NewApp(db, logger)
    r := chi.NewRouter()
    r.Mount("/", app.Routes())
    srv := &http.Server{
        Addr:    ":" + port,
        Handler: r,
    }
    logger.Info("starting", "port", port)
    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        logger.Error("server", "error", err)
    }
}