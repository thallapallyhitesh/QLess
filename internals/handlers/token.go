package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type CreateTokenRequest struct {
	QueueID int64 `json:"queue_id"`
}

func (h *Handler) CreateToken() http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		var req CreateTokenRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		token, err := h.services.CreateToken(req.QueueID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)

		json.NewEncoder(w).Encode(token)
	}
}

func (h *Handler) ServeNextToken() http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		idStr := r.URL.Query().Get("queue_id")

		queueID, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			http.Error(w, "invalid queue id", http.StatusBadRequest)
			return
		}

		if err := h.services.ServeNextToken(queueID); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"message": "next token served",
		})
	}
}

func (h *Handler) DeleteToken() http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		idStr := r.URL.Query().Get("id")

		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			http.Error(w, "invalid token id", http.StatusBadRequest)
			return
		}

		if err := h.services.DeleteToken(id); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"message": "token deleted",
		})
	}
}

func (h *Handler) GetTokenStatus() http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		queueIDStr := r.URL.Query().Get("queue_id")
		numberStr := r.URL.Query().Get("number")

		queueID, err := strconv.ParseInt(queueIDStr, 10, 64)
		if err != nil {
			http.Error(w, "invalid queue id", http.StatusBadRequest)
			return
		}

		number, err := strconv.Atoi(numberStr)
		if err != nil {
			http.Error(w, "invalid token number", http.StatusBadRequest)
			return
		}

		token, err := h.services.GetTokenStatus(queueID, number)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(token)
	}
}