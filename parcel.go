package main

import (
	"database/sql"
	"fmt"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	query := `
		INSERT INTO parcel (client, status, address, created_at)
		VALUES (?, ?, ?, ?)
	`
	result, err := s.db.Exec(query, p.Client, p.Status, p.Address, p.CreatedAt)
	if err != nil {
		return 0, fmt.Errorf("error when adding a parcel: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get the ID of the new package: %w", err)
	}

	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	query := `
		SELECT number, client, status, address, created_at
		FROM parcel
		WHERE number = ?
	`
	var p Parcel
	err := s.db.QueryRow(query, number).Scan(
		&p.Number,
		&p.Client,
		&p.Status,
		&p.Address,
		&p.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return Parcel{}, fmt.Errorf("package with %d number not found", number)
		}
		return Parcel{}, fmt.Errorf("error when receiving a parcel: %w", err)
	}

	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	query := `
		SELECT number, client, status, address, created_at
		FROM parcel
		WHERE client = ?
	`
	rows, err := s.db.Query(query, client)
	if err != nil {
		return nil, fmt.Errorf("error when requesting client packages %d: %w", client, err)
	}
	defer rows.Close()

	var parcels []Parcel
	for rows.Next() {
		var p Parcel
		err := rows.Scan(
			&p.Number,
			&p.Client,
			&p.Status,
			&p.Address,
			&p.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning the package line: %w", err)
		}
		parcels = append(parcels, p)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error reading query results: %w", err)
	}

	return parcels, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	query := `
		UPDATE parcel
		SET status = ?
		WHERE number = ?
	`
	result, err := s.db.Exec(query, status, number)
	if err != nil {
		return fmt.Errorf("error when updating the parcel status %d: %w", number, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to determine the number of modified rows: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("package with %d number not found", number)
	}

	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	p, err := s.Get(number)
	if err != nil {
		return err
	}

	if p.Status != ParcelStatusRegistered {
		return fmt.Errorf("the address can only be changed for packages with the status '%s'", ParcelStatusRegistered)
	}

	query := `
		UPDATE parcel
		SET address = ?
		WHERE number = ?
	`
	result, err := s.db.Exec(query, address, number)
	if err != nil {
		return fmt.Errorf("error when updating the parcel address %d: %w", number, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to determine the number of modified rows: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("package with %d number not found", number)
	}

	return nil
}

func (s ParcelStore) Delete(number int) error {
	p, err := s.Get(number)
	if err != nil {
		return err
	}

	if p.Status != ParcelStatusRegistered {
		return fmt.Errorf("you can only delete parcels with the status %s", ParcelStatusRegistered)
	}

	query := `
		DELETE FROM parcel
		WHERE number = ?
	`
	result, err := s.db.Exec(query, number)
	if err != nil {
		return fmt.Errorf("error when deleting package %d: %w", number, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("could not determine the number of deleted rows: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("package with %d number not found", number)
	}

	return nil
}
