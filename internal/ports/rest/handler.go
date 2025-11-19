package rest

import (
    "encoding/json"
    "net/http"
    "strconv"

    "github.com/go-chi/chi/v5"

    "github.com/Bulat103/wasm_bot_rest_server/internal/domain"
    "github.com/Bulat103/wasm_bot_rest_server/internal/usecase"
)

func RegisterRoutes(r chi.Router, svc *usecase.Service) {
    r.Route("/items", func(rt chi.Router) {
        rt.Get("/", listItems(svc))
        rt.Post("/", createItem(svc))
        rt.Get("/{id}", getItem(svc))
        rt.Put("/{id}", updateItem(svc))
        rt.Delete("/{id}", deleteItem(svc))
    })
}

func listItems(svc *usecase.Service) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        items, err := svc.ListItems(r.Context())
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        w.Header().Set("Content-Type", "application/json")
        _ = json.NewEncoder(w).Encode(items)
    }
}

func createItem(svc *usecase.Service) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var in struct{
            Title string `json:"title"`
            Description string `json:"description"`
        }
        if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
            http.Error(w, "invalid body", http.StatusBadRequest)
            return
        }
        it := &domain.Item{Title: in.Title, Description: in.Description}
        if err := svc.CreateItem(r.Context(), it); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusCreated)
        _ = json.NewEncoder(w).Encode(it)
    }
}

func getItem(svc *usecase.Service) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        idStr := chi.URLParam(r, "id")
        id, err := strconv.ParseInt(idStr, 10, 64)
        if err != nil {
            http.Error(w, "invalid id", http.StatusBadRequest)
            return
        }
        it, err := svc.GetItem(r.Context(), id)
        if err != nil {
            http.Error(w, err.Error(), http.StatusNotFound)
            return
        }
        w.Header().Set("Content-Type", "application/json")
        _ = json.NewEncoder(w).Encode(it)
    }
}

func updateItem(svc *usecase.Service) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        idStr := chi.URLParam(r, "id")
        id, err := strconv.ParseInt(idStr, 10, 64)
        if err != nil {
            http.Error(w, "invalid id", http.StatusBadRequest)
            return
        }
        var in struct{
            Title string `json:"title"`
            Description string `json:"description"`
        }
        if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
            http.Error(w, "invalid body", http.StatusBadRequest)
            return
        }
        it := &domain.Item{ID: id, Title: in.Title, Description: in.Description}
        if err := svc.UpdateItem(r.Context(), it); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        w.WriteHeader(http.StatusNoContent)
    }
}

func deleteItem(svc *usecase.Service) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        idStr := chi.URLParam(r, "id")
        id, err := strconv.ParseInt(idStr, 10, 64)
        if err != nil {
            http.Error(w, "invalid id", http.StatusBadRequest)
            return
        }
        if err := svc.DeleteItem(r.Context(), id); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        w.WriteHeader(http.StatusNoContent)
    }
}
