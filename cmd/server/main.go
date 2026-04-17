package main

import (
    "crypto/tls"
    "database/sql"
    "log"
    "net/http"

    _ "github.com/lib/pq"

    "example.com/pz5-security/internal/config"
    "example.com/pz5-security/internal/httpapi"
    "example.com/pz5-security/internal/student"
)

func redirectToHTTPS(w http.ResponseWriter, r *http.Request) {
    target := "https://localhost:8443" + r.URL.Path
    if r.URL.RawQuery != "" {
        target += "?" + r.URL.RawQuery
    }
    http.Redirect(w, r, target, http.StatusMovedPermanently)
}

func main() {
    cfg := config.New()

    db, err := sql.Open("postgres", cfg.DSN)
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    if err := db.Ping(); err != nil {
        log.Fatal(err)
    }

    repo := student.NewRepo(db)

    stmt, err := repo.PrepareGetByID()
    if err != nil {
        log.Fatal(err)
    }
    defer stmt.Close()

    handler := httpapi.NewHandler(repo, stmt)

    mux := http.NewServeMux()
    mux.HandleFunc("/health", handler.Health)
    mux.HandleFunc("/students", handler.GetStudentByID)
    mux.HandleFunc("/students/by-email", handler.GetStudentByEmail)
    mux.HandleFunc("/demo/injection", handler.DemoInjection)

    cert, err := tls.LoadX509KeyPair(cfg.CertFile, cfg.KeyFile)
    if err != nil {
        log.Fatal(err)
    }

    tlsConfig := &tls.Config{
        Certificates: []tls.Certificate{cert},
    }

    server := &http.Server{
        Addr:      cfg.Addr,
        Handler:   mux,
        TLSConfig: tlsConfig,
    }

    go func() {
        log.Println("HTTP redirect server started on :8080")
        if err := http.ListenAndServe(":8080", http.HandlerFunc(redirectToHTTPS)); err != nil {
            log.Fatal(err)
        }
    }()

    log.Printf("HTTPS server started on https://localhost%s", cfg.Addr)
    log.Fatal(server.ListenAndServeTLS("", ""))
}
