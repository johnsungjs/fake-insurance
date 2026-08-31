package customer

import (
	"context"
	"database/sql"
)

type MySQLRepository struct {
	db *sql.DB
}

func NewMySQLRepository(db *sql.DB) *MySQLRepository {
	return &MySQLRepository{
		db: db,
	}
}

func (r *MySQLRepository) Create(
	ctx context.Context,
	customer *Customer,
) error {
	query := `
		INSERT INTO customers (name, email)
		values (?,?)
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		customer.Name,
		customer.Email,
	)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	customer.ID = uint64(id)

	return nil
}

func (r *MySQLRepository) FindByID(
	ctx context.Context,
	id uint64,
) (*Customer, error) {

	query := `
		SELECT id, name, email, created_at
		FROM customers
		WHERE id = ?
	`

	customer := &Customer{}

	err := r.db.QueryRowContext(
		ctx,
		query,
		id,
	).Scan(
		&customer.ID,
		&customer.Name,
		&customer.Email,
		&customer.createdAt,
	)

	if err != nil {
		return nil, err
	}

	return customer, nil

}
