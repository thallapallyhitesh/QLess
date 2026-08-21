package repository


import (
	"QueueLess/internals/models"
)

func (r *Repository) CreateToken(token *models.Tokens) error {

	query := `
		INSERT INTO tokens(queue_id, token_number, status)
		VALUES($1, $2, $3)
	`

	_, err := r.db.Exec(
		query,
		token.QueueID,
		token.TokenNumber,
		token.Status,
	)

	return err
} 

func (r *Repository) DeleteToken(id int64) error {

	query := `
		DELETE FROM tokens
		WHERE id = $1
	`

	_, err := r.db.Exec(query, id)

	return err
}

func (r *Repository) GetTokenByNumber(queueID int64, number int) (*models.Tokens, error) {

	query := `
		SELECT
			id,
			queue_id,
			token_number,
			status
		FROM tokens
		WHERE queue_id = $1 AND token_number = $2
	`

	var token models.Tokens
	err := r.db.QueryRow(query, queueID, number).Scan(
		&token.ID,
		&token.QueueID,
		&token.TokenNumber,
		&token.Status,
	)
	if err != nil {
		return nil, err
	}

	return &token, nil
}

func (r *Repository) GetTokensByQueue(queueID int64) ([]models.Tokens, error) {

		query := `
		SELECT
			id,
			queue_id,
			token_number,
			status
		FROM tokens
		WHERE queue_id = $1
		ORDER BY token_number
	`
	rows,err:=r.db.Query(query,queueID)

	if err != nil {
		return nil, err
	}

	var tokens []models.Tokens

	for rows.Next(){
		var t models.Tokens
		err:=rows.Scan(
			&t.ID,
			&t.QueueID,
			&t.TokenNumber,
			&t.Status,
		)
		if err != nil{
			return nil, err
		}
		tokens = append(tokens, t)
	}
	return tokens, rows.Err()
}

func (r *Repository) UpdateTokenStatus(id int64, status models.TokenStatus) error {

	query := `
		UPDATE tokens
		SET status = $1
		WHERE id = $2
	`
	_, err := r.db.Exec(query, status, id)
	return err
}

func (r *Repository) GetLatestTokenNumber(queueID int64) (int, error) {

	query := `
		SELECT COALESCE(MAX(token_number), 0)
		FROM tokens
		WHERE queue_id = $1
	`

	var latest int

	err := r.db.QueryRow(query, queueID).Scan(&latest)
	if err != nil {
		return 0, err
	}

	return latest, nil
}