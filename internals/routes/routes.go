package routes

import (
	
	"net/http"

	"QueueLess/internals/handlers"
	"QueueLess/internals/middleware"
)

func Register(h *handlers.Handler, jwtSecret string) *http.ServeMux{
	mux:=http.NewServeMux()

		// Public Route
	mux.Handle("/login", h.Login(jwtSecret))

	//Queueus
	mux.Handle("/queues",middleware.Auth(jwtSecret)(h.GetAllQueues()))
	mux.Handle("/queue", middleware.Auth(jwtSecret)(h.GetQueue()))
	mux.Handle("/queue/create", middleware.Auth(jwtSecret)(h.CreateQueue()))
	mux.Handle("/queue/pause", middleware.Auth(jwtSecret)(h.PauseQueue()))
	mux.Handle("/queue/resume", middleware.Auth(jwtSecret)(h.ResumeQueue()))
	mux.Handle("/queue/delete", middleware.Auth(jwtSecret)(h.DeleteQueue()))

	// Token Routes
	mux.Handle("/token/create", middleware.Auth(jwtSecret)(h.CreateToken()))
	mux.Handle("/token/next", middleware.Auth(jwtSecret)(h.ServeNextToken()))
	mux.Handle("/token/delete", middleware.Auth(jwtSecret)(h.DeleteToken()))

		// Public Route
	mux.HandleFunc("/token/status", h.GetTokenStatus())

	return mux

}