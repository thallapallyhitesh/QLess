package handlers

import (
	"encoding/json"
	"net/http"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Login(secert string) http.HandlerFunc{

	return func(w http.ResponseWriter, r *http.Request) {

		var req LoginRequest
		if err:=json.NewDecoder(r.Body).Decode(&req);err!=nil{
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}


		token,err:=h.services.AdminLogin(req.Email,req.Password,secert)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type","application/json")

		json.NewEncoder(w).Encode(map[string]string{
			"token":token,
		})
	}
}