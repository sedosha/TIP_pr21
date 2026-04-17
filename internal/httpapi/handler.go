package httpapi

import (
    "database/sql"
    "encoding/json"
    "net/http"
    "regexp"
    "strconv"

    "example.com/pz5-security/internal/student"
)

type Handler struct {
    repo *student.Repo
    stmt *sql.Stmt
}

func NewHandler(repo *student.Repo, stmt *sql.Stmt) *Handler {
    return &Handler{
        repo: repo,
        stmt: stmt,
    }
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }

    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    json.NewEncoder(w).Encode(map[string]string{
        "status": "ok",
        "scheme": "https",
    })
}

func (h *Handler) GetStudentByID(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }

    rawID := r.URL.Query().Get("id")
    if rawID == "" {
        http.Error(w, "id is required", http.StatusBadRequest)
        return
    }

    id, err := strconv.ParseInt(rawID, 10, 64)
    if err != nil || id <= 0 {
        http.Error(w, "invalid id", http.StatusBadRequest)
        return
    }

    var st student.Student
    err = h.stmt.QueryRow(id).Scan(&st.ID, &st.FullName, &st.StudyGroup, &st.Email)
    if err != nil {
        if err == sql.ErrNoRows {
            http.Error(w, "student not found", http.StatusNotFound)
            return
        }
        http.Error(w, "internal server error", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    json.NewEncoder(w).Encode(st)
}

func isValidEmail(email string) bool {
    re := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
    return re.MatchString(email)
}

func (h *Handler) GetStudentByEmail(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }

    email := r.URL.Query().Get("email")
    if email == "" {
        http.Error(w, "email is required", http.StatusBadRequest)
        return
    }

    if !isValidEmail(email) {
        http.Error(w, "invalid email format", http.StatusBadRequest)
        return
    }

    st, err := h.repo.GetByEmail(email)
    if err != nil {
        if err == student.ErrStudentNotFound {
            http.Error(w, "student not found", http.StatusNotFound)
            return
        }
        http.Error(w, "internal server error", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    json.NewEncoder(w).Encode(st)
}

func (h *Handler) DemoInjection(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }

    h.repo.DemonstrateInjection()

    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    json.NewEncoder(w).Encode(map[string]string{
        "message": "SQL injection demo completed. Check server logs.",
    })
}
