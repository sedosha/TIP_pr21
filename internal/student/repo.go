package student

import (
    "database/sql"
    "errors"
    "fmt"
)

var ErrStudentNotFound = errors.New("student not found")

type Repo struct {
    db *sql.DB
}

func NewRepo(db *sql.DB) *Repo {
    return &Repo{db: db}
}

// НЕБЕЗОПАСНО! Только для демонстрации SQL-инъекции
func (r *Repo) UnsafeGetByID(rawID string) (*Student, error) {
    query := "SELECT id, full_name, study_group, email FROM students WHERE id = " + rawID
    row := r.db.QueryRow(query)

    var st Student
    err := row.Scan(&st.ID, &st.FullName, &st.StudyGroup, &st.Email)
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, ErrStudentNotFound
        }
        return nil, err
    }
    return &st, nil
}

// БЕЗОПАСНО: параметризованный запрос
func (r *Repo) GetByID(id int64) (*Student, error) {
    row := r.db.QueryRow(
        "SELECT id, full_name, study_group, email FROM students WHERE id = $1",
        id,
    )

    var st Student
    err := row.Scan(&st.ID, &st.FullName, &st.StudyGroup, &st.Email)
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, ErrStudentNotFound
        }
        return nil, err
    }
    return &st, nil
}

// Prepared statement
func (r *Repo) PrepareGetByID() (*sql.Stmt, error) {
    return r.db.Prepare("SELECT id, full_name, study_group, email FROM students WHERE id = $1")
}

// Безопасный поиск по email
func (r *Repo) GetByEmail(email string) (*Student, error) {
    row := r.db.QueryRow(
        "SELECT id, full_name, study_group, email FROM students WHERE email = $1",
        email,
    )

    var st Student
    err := row.Scan(&st.ID, &st.FullName, &st.StudyGroup, &st.Email)
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, ErrStudentNotFound
        }
        return nil, err
    }
    return &st, nil
}

// Демонстрация SQL-инъекции
func (r *Repo) DemonstrateInjection() {
    fmt.Println("\n=== ДЕМОНСТРАЦИЯ SQL-ИНЪЕКЦИИ ===")
    
    // Нормальный запрос
    student, err := r.UnsafeGetByID("1")
    if err == nil {
        fmt.Printf("Нормальный запрос: id=1 -> %s\n", student.FullName)
    }

    // Вредоносный запрос с SQL-инъекцией
    fmt.Println("\nПопытка SQL-инъекции: id=1 OR 1=1")
    maliciousID := "1 OR 1=1"
    students, err := r.UnsafeGetAll(maliciousID)
    if err == nil {
        fmt.Printf("Результат инъекции: получено %d записей (должна быть только одна!)\n", len(students))
        for _, s := range students {
            fmt.Printf("  - %s (id=%d)\n", s.FullName, s.ID)
        }
    }
}

// Вспомогательный метод для демонстрации инъекции
func (r *Repo) UnsafeGetAll(condition string) ([]Student, error) {
    query := "SELECT id, full_name, study_group, email FROM students WHERE id = " + condition
    rows, err := r.db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var students []Student
    for rows.Next() {
        var st Student
        if err := rows.Scan(&st.ID, &st.FullName, &st.StudyGroup, &st.Email); err != nil {
            return nil, err
        }
        students = append(students, st)
    }
    return students, nil
}
