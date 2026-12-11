package store

import (
	"context"
	"database/sql"
)

type Roles struct {
	Id          int64  `json:"id"`
	Name        string `json:"name"`
	Level       int64  `json:"level"`
	Description string `json:"descriptsion"`
}

type RolesStore struct {
	db *sql.DB
}

func (r *RolesStore) GetRoleByName(ctx context.Context, RequiredRole string) (*Roles, error) {
	role := &Roles{}
	query := `
		SELECT id,name,level,description from roles where name=$1
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	err := r.db.QueryRowContext(
		ctx,
		query,
		RequiredRole,
	).Scan(
		&role.Id,
		&role.Name,
		&role.Level,
		&role.Description,
	)
	if err != nil {
		return nil, err
	}
	return role, nil
}
