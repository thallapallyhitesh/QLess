package services

import "QueueLess/internals/repository"

type Services struct{
	repo *repository.Repository
}

func NewServices(repo *repository.Repository) *Services{
	return &Services{
		repo: repo,
	}
}