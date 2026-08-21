package handlers

import (
	"QueueLess/internals/models"
	"encoding/json"
	"net/http"
	"strconv"
)

type CreateQueueRequest struct {
	Name           string `json:"name"`
	AverageWaitMin int    `json:"average_wait_min"`
}

func (h *Handler) CreateQueue() http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request) {
		var req CreateQueueRequest

		if err:=json.NewDecoder(r.Body).Decode(&req); err!=nil{
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		queue:=&models.Queue{
			Name: req.Name,
			AverageWaitMin: req.AverageWaitMin,
		}

		if err:=h.services.CreateQueue(queue); err!=nil{
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}


		w.WriteHeader(http.StatusCreated)

		json.NewEncoder(w).Encode(map[string]string{
			"message":"queue craeted successfully",
		})
	}
}

func (h *Handler) GetAllQueues() http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		queues, err := h.services.GetAllQueues()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(queues)
	}
}

func (h *Handler) GetQueue() http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		idstr:=r.URL.Query().Get("id")
		id,err:=strconv.ParseInt(idstr,10,64)
		if err != nil {
			http.Error(w, "invalid queue id", http.StatusBadRequest)
			return
		}

		queue,err:=h.services.GetQueueByID(id)
				if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(queue)
	}
}

func (h *Handler) PauseQueue() http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		idStr := r.URL.Query().Get("id")

		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			http.Error(w, "invalid queue id", http.StatusBadRequest)
			return
		}

		if err := h.services.PauseQueue(id); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"message": "queue paused",
		})
	}
}

func (h *Handler) ResumeQueue() http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		idStr := r.URL.Query().Get("id")

		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			http.Error(w, "invalid queue id", http.StatusBadRequest)
			return
		}

		if err := h.services.ResumeQueue(id); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"message": "queue resumed",
		})
	}
}

func (h *Handler) DeleteQueue() http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		idStr := r.URL.Query().Get("id")

		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			http.Error(w, "invalid queue id", http.StatusBadRequest)
			return
		}

		if err := h.services.DeleteQueue(id); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"message": "queue deleted",
		})
	}
}