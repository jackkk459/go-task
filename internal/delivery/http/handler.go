package http

import (
    "database/sql"
    "encoding/json"
    "log"
    "net/http"
    "regexp"
    "strconv"
    "strings"
    "time"
    
    "subscriptions/internal/domain"
    "subscriptions/internal/usecase"
)

var uuidRegex = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type Handler struct {
    uc *usecase.SubscriptionUseCase
}

func New(uc *usecase.SubscriptionUseCase) *Handler {
    return &Handler{uc: uc}
}

func parseMonth(v string) (time.Time, error) {
    if v == "" {
        return time.Time{}, nil
    }
    t, err := time.Parse("01-2006", v)
    if err != nil {
        return time.Time{}, err
    }
    return t, nil
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    var req struct {
        Service string `json:"service_name"`
        Price   int    `json:"price"`
        UserID  string `json:"user_id"`
        Start   string `json:"start_date"`
        End     string `json:"end_date,omitempty"`
    }

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        log.Printf("JSON decode error: %v", err)
        return
    }

    // Валидация
    if req.Service == "" || req.Price <= 0 || req.UserID == "" || req.Start == "" {
        http.Error(w, "Missing required fields", http.StatusBadRequest)
        return
    }
    
    if !uuidRegex.MatchString(strings.ToLower(req.UserID)) {
        http.Error(w, "Invalid UUID format", http.StatusBadRequest)
        return
    }

    startDate, err := parseMonth(req.Start)
    if err != nil {
        http.Error(w, "Invalid start_date format (MM-YYYY)", http.StatusBadRequest)
        return
    }

    var endDate time.Time
    if req.End != "" {
        endDate, err = parseMonth(req.End)
        if err != nil {
            http.Error(w, "Invalid end_date format (MM-YYYY)", http.StatusBadRequest)
            return
        }
    }

    s := domain.Subscription{
        Service:   req.Service,
        Price:     req.Price,
        UserID:    req.UserID,
        StartDate: startDate,
        EndDate:   endDate,
    }

    if err := h.uc.Create(r.Context(), &s); err != nil {
        log.Printf("Create subscription error: %v", err)
        http.Error(w, "Internal server error", http.StatusInternalServerError)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(s)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    idStr := r.URL.Query().Get("id")
    if idStr == "" {
        http.Error(w, "Missing id parameter", http.StatusBadRequest)
        return
    }
    
    id, err := strconv.ParseInt(idStr, 10, 64)
    if err != nil {
        http.Error(w, "Invalid id parameter", http.StatusBadRequest)
        return
    }

    subscription, err := h.uc.GetByID(r.Context(), id)
    if err != nil {
        if err == sql.ErrNoRows {
            http.Error(w, "Subscription not found", http.StatusNotFound)
        } else {
            log.Printf("Get subscription error: %v", err)
            http.Error(w, "Internal server error", http.StatusInternalServerError)
        }
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(subscription)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPut {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    idStr := r.URL.Query().Get("id")
    if idStr == "" {
        http.Error(w, "Missing id parameter", http.StatusBadRequest)
        return
    }
    
    id, err := strconv.ParseInt(idStr, 10, 64)
    if err != nil {
        http.Error(w, "Invalid id parameter", http.StatusBadRequest)
        return
    }

    var req struct {
        Service string `json:"service_name"`
        Price   int    `json:"price"`
        Start   string `json:"start_date"`
        End     string `json:"end_date,omitempty"`
    }

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        log.Printf("JSON decode error: %v", err)
        return
    }

    // Валидация
    if req.Service == "" || req.Price <= 0 || req.Start == "" {
        http.Error(w, "Missing required fields", http.StatusBadRequest)
        return
    }

    startDate, err := parseMonth(req.Start)
    if err != nil {
        http.Error(w, "Invalid start_date format (MM-YYYY)", http.StatusBadRequest)
        return
    }

    var endDate time.Time
    if req.End != "" {
        endDate, err = parseMonth(req.End)
        if err != nil {
            http.Error(w, "Invalid end_date format (MM-YYYY)", http.StatusBadRequest)
            return
        }
    }

    s := domain.Subscription{
        ID:        id,
        Service:   req.Service,
        Price:     req.Price,
        StartDate: startDate,
        EndDate:   endDate,
    }

    if err := h.uc.Update(r.Context(), &s); err != nil {
        log.Printf("Update subscription error: %v", err)
        http.Error(w, "Internal server error", http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodDelete {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    idStr := r.URL.Query().Get("id")
    if idStr == "" {
        http.Error(w, "Missing id parameter", http.StatusBadRequest)
        return
    }
    
    id, err := strconv.ParseInt(idStr, 10, 64)
    if err != nil {
        http.Error(w, "Invalid id parameter", http.StatusBadRequest)
        return
    }

    if err := h.uc.Delete(r.Context(), id); err != nil {
        log.Printf("Delete subscription error: %v", err)
        http.Error(w, "Internal server error", http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    subscriptions, err := h.uc.List(r.Context())
    if err != nil {
        log.Printf("List subscriptions error: %v", err)
        http.Error(w, "Internal server error", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(subscriptions)
}

func (h *Handler) Sum(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    fromStr := r.URL.Query().Get("from")
    toStr := r.URL.Query().Get("to")
    if fromStr == "" || toStr == "" {
        http.Error(w, "Missing required parameters: from, to", http.StatusBadRequest)
        return
    }

    from, err := parseMonth(fromStr)
    if err != nil {
        http.Error(w, "Invalid from parameter format (MM-YYYY)", http.StatusBadRequest)
        return
    }
    
    to, err := parseMonth(toStr)
    if err != nil {
        http.Error(w, "Invalid to parameter format (MM-YYYY)", http.StatusBadRequest)
        return
    }

    userID := r.URL.Query().Get("user_id")
    service := r.URL.Query().Get("service")

    sum, err := h.uc.Sum(r.Context(), from, to, userID, service)
    if err != nil {
        log.Printf("Sum calculation error: %v", err)
        http.Error(w, "Internal server error", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]int{"sum": sum})
}
