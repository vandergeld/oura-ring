package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

type Ring struct {
	ID                 int64
	SerialNumber       sql.NullString
	OuraDeviceID       sql.NullString
	HardwareType       sql.NullString
	FirmwareVersion    sql.NullString
	Model              string
	Color              string
	Size               string
	Owner              string
	Nickname           sql.NullString
	BuyDate            time.Time
	PurchasePrice      sql.NullFloat64
	Currency           sql.NullString
	PurchaseSource     sql.NullString
	OrderNumber        sql.NullString
	WarrantyExpiration sql.NullTime
	Status             sql.NullString
	LastSeen           sql.NullTime
	Image              sql.NullString
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          sql.NullTime
}

func (r Ring) ToJSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

func ringsByOwner(db *sql.DB, owner string) ([]Ring, error) {
	var rings []Ring

	rows, err := db.Query("SELECT * FROM rings WHERE owner = ?", owner)
	if err != nil {
		return nil, fmt.Errorf("failed to query rings: %w", err)
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			return
		}
	}(rows)

	for rows.Next() {
		var ring Ring
		err := rows.Scan(
			&ring.ID,
			&ring.SerialNumber,
			&ring.OuraDeviceID,
			&ring.HardwareType,
			&ring.FirmwareVersion,
			&ring.Model,
			&ring.Color,
			&ring.Size,
			&ring.Owner,
			&ring.Nickname,
			&ring.BuyDate,
			&ring.PurchasePrice,
			&ring.Currency,
			&ring.PurchaseSource,
			&ring.OrderNumber,
			&ring.WarrantyExpiration,
			&ring.Status,
			&ring.LastSeen,
			&ring.Image,
			&ring.CreatedAt,
			&ring.UpdatedAt,
			&ring.DeletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan ring: %w", err)
		}
		rings = append(rings, ring)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate over rows: %w", err)
	}

	return rings, nil
}
