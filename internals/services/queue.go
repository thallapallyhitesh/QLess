package services

import (
	"QueueLess/internals/models"
	"errors"
)

func (s *Services) CreateQueue(queue *models.Queue) error {

	if queue.Name==" "{
		return errors.New("Queue name cannot be empty")
	}

	return s.repo.CreateQueue(queue)
}

func (s *Services) GetQueueByID(id int64) (*models.Queue, error) {
	return s.repo.GetQueueByID(id)
}

func (s *Services) GetAllQueues() ([]models.Queue, error) {
	return s.repo.GetAllQueues()
}

func (s *Services) PauseQueue(id int64) error {
	queue, err := s.repo.GetQueueByID(id)
	if err != nil {
		return err
	}
	if queue.Status == models.QueueClosed {
		return errors.New("Queue is already paused")
	}
	return s.repo.PauseQueue(id)
}

func (s *Services) ResumeQueue(id int64) error {
	queue, err := s.repo.GetQueueByID(id)
	if err != nil {
		return err
	}
	if queue.Status != models.QueueClosed {
		return errors.New("Queue is not paused")
	}
	return s.repo.ResumeQueue(id)
}

func (s *Services) DeleteQueue(id int64) error {
	return s.repo.DeleteQueue(id)
}