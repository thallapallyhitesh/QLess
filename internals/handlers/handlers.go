package handlers

import(
	"QueueLess/internals/services"
)

type Handler struct{
	services *services.Services
}

func New(service *services.Services) *Handler{
		return &Handler{
		services: service,
	}
}