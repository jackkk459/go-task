package http

import "net/http"

func Router(h *Handler) http.Handler {
    mux := http.NewServeMux()
    
    // Обработка /subscriptions
    mux.HandleFunc("/subscriptions", func(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case http.MethodPost:
            h.Create(w, r)
        case http.MethodGet:
            if r.URL.Query().Get("id") != "" {
                h.GetByID(w, r)
            } else {
                h.List(w, r)
            }
        case http.MethodPut:
            h.Update(w, r)
        case http.MethodDelete:
            h.Delete(w, r)
        default:
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        }
    })
    
    // Обработка /subscriptions/sum
    mux.HandleFunc("/subscriptions/sum", h.Sum)
    
    return mux
}
