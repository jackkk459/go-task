package main

import (
    "context"
    "database/sql"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"
    
    _ "github.com/lib/pq"
    "subscriptions/internal/config"
    httpDelivery "subscriptions/internal/delivery/http"
    "subscriptions/internal/repository/postgres"
    "subscriptions/internal/usecase"
)

func main() {
    cfg := config.MustLoad()

    // Retry connection to database
    var db *sql.DB
    var err error
    
    maxRetries := 10
    for i := 0; i < maxRetries; i++ {
        db, err = sql.Open("postgres", cfg.DBDSN)
        if err != nil {
            log.Printf("Failed to open DB connection (attempt %d/%d): %v", i+1, maxRetries, err)
            time.Sleep(2 * time.Second)
            continue
        }
        
        ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
        err = db.PingContext(ctx)
        cancel()
        
        if err != nil {
            log.Printf("DB ping failed (attempt %d/%d): %v", i+1, maxRetries, err)
            db.Close()
            time.Sleep(2 * time.Second)
        } else {
            log.Println("Successfully connected to database")
            break
        }
    }
    
    if err != nil {
        log.Fatal("Failed to connect to DB after retries:", err)
    }
    
    defer db.Close()

    // Set connection pool settings
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(25)
    db.SetConnMaxLifetime(5 * time.Minute)

    repo := postgres.New(db)
    uc := usecase.New(repo)
    h := httpDelivery.New(uc)

    server := &http.Server{
        Addr:    ":" + cfg.HTTPPort,
        Handler: httpDelivery.Router(h),
    }

    // Graceful shutdown
    go func() {
        log.Println("Service started on port", cfg.HTTPPort)
        if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatal("Server failed:", err)
        }
    }()

    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    log.Println("Shutting down server...")

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    if err := server.Shutdown(ctx); err != nil {
        log.Fatal("Server forced to shutdown:", err)
    }
    log.Println("Server stopped")
}
