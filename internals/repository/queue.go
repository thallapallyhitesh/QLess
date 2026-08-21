package repository

import (
	"QueueLess/internals/models"
	_ "database/sql"
)

func (r *Repository) CreateQueue(queue *models.Queue) error {
	query := `INSERT INTO queues (name, current_token, average_wait_min, status) VALUES ($1, $2, $3, $4)`

	_,err:= r.db.Exec(query,queue.Name,queue.CurrentToken,queue.AverageWaitMin,queue.Status)

	if err != nil {
		return err
	}

	return nil
}

func (r *Repository) GetQueueByID(id int64) (*models.Queue, error) {
		query := `
		SELECT
			id,
			name,
			current_token,
			average_wait_min,
			status
		FROM queues
		WHERE id = $1
	`
	var q models.Queue
	err:=r.db.QueryRow(query,id).Scan(
		&q.ID,
		&q.Name,
		&q.CurrentToken,
		&q.AverageWaitMin,
		&q.Status,
	)
	if err != nil {
		return nil, err
	}

	return &q, nil
}

func (r *Repository) GetAllQueues() ([]models.Queue, error) {
		query := `
		SELECT
			id,
			name,
			current_token,
			average_wait_min,
			status
		FROM queues
		ORDER BY id DESC
	`
		rows, err := r.db.Query(query)

		if err != nil {
		return nil, err
		}

		var queues []models.Queue

		for rows.Next(){
			 var q models.Queue
			 err:= rows.Scan(&q.ID,
			&q.Name,
			&q.CurrentToken,
			&q.AverageWaitMin,
			&q.Status,)
			if err != nil {
			return nil, err
			}
			queues = append(queues, q)
		}
	return queues, rows.Err()
}

func (r *Repository) PauseQueue(id int64) error {

	query := `
		UPDATE queues
		SET status = $1
		WHERE id = $2
	`

	_, err := r.db.Exec(query, models.QueueClosed, id)

	return err
}

func (r *Repository) ResumeQueue(id int64) error {

		query := `
		UPDATE queues
		SET status = $1
		WHERE id = $2
	`

	_, err := r.db.Exec(query, models.QueueOpen, id)

	return err
}

func (r *Repository) DeleteQueue(id int64) error {

	query := `
		DELETE FROM queues
		WHERE id = $1
	`

	_, err := r.db.Exec(query, id)

	return err
}

func (r *Repository) UpdateCurrentToken(queueID int64, token int) error {

		query := `
		UPDATE queues
		SET current_token = $1
		WHERE id = $2
	`

	_, err := r.db.Exec(query, token, queueID)
	if err != nil {
		return err
	}

	return nil
}
