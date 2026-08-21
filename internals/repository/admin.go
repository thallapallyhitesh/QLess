package repository

import (
	"QueueLess/internals/models"
)

func (r *Repository) GetAdminByEmail(email string) (*models.Admin, error) {

		query := `
		SELECT
			id,
			name,
			email,
			password
		FROM admins
		WHERE email = $1
	`

	var admin models.Admin

	err := r.db.QueryRow(query, email).Scan(
		&admin.ID,
		&admin.Name,
		&admin.Email,
		&admin.Password,
	)

	if err != nil {
		return nil, err
	}

	return &admin, nil
}

