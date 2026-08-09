package repository

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/rafael0502/DesafioSerasa/internal/domain"
)

type MySQLRepository struct {
	db *sql.DB
}

func NewMySQLRepository(db *sql.DB) Repository {
	return &MySQLRepository{db: db}
}

func (r *MySQLRepository) EnsureSchema() error {
	schema := []string{
		`CREATE DATABASE IF NOT EXISTS DESAFIOSERASA CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;`,
		`USE DESAFIOSERASA;`,
		`CREATE TABLE IF NOT EXISTS trucks (id BIGINT AUTO_INCREMENT PRIMARY KEY, plate VARCHAR(20) NOT NULL UNIQUE, created_at DATETIME DEFAULT CURRENT_TIMESTAMP);`,
		`CREATE TABLE IF NOT EXISTS grain_types (id BIGINT AUTO_INCREMENT PRIMARY KEY, name VARCHAR(80) NOT NULL UNIQUE, purchase_price_per_ton DOUBLE NOT NULL, available_tons DOUBLE NOT NULL DEFAULT 0, created_at DATETIME DEFAULT CURRENT_TIMESTAMP);`,
		`CREATE TABLE IF NOT EXISTS branches (id BIGINT AUTO_INCREMENT PRIMARY KEY, name VARCHAR(120) NOT NULL UNIQUE, location VARCHAR(200) NOT NULL, created_at DATETIME DEFAULT CURRENT_TIMESTAMP);`,
		`CREATE TABLE IF NOT EXISTS scales (id BIGINT AUTO_INCREMENT PRIMARY KEY, branch_id BIGINT NOT NULL, name VARCHAR(120) NOT NULL, authorized BOOLEAN DEFAULT TRUE, auth_token VARCHAR(255) NOT NULL UNIQUE, created_at DATETIME DEFAULT CURRENT_TIMESTAMP, FOREIGN KEY (branch_id) REFERENCES branches(id));`,
		`CREATE TABLE IF NOT EXISTS transactions (id BIGINT AUTO_INCREMENT PRIMARY KEY, truck_id BIGINT NOT NULL, grain_type_id BIGINT NOT NULL, branch_id BIGINT NOT NULL, scale_id BIGINT, tare_kg DOUBLE NOT NULL, gross_kg DOUBLE, net_kg DOUBLE, cost DOUBLE, status VARCHAR(40) NOT NULL, start_time DATETIME NOT NULL, end_time DATETIME, created_at DATETIME DEFAULT CURRENT_TIMESTAMP, FOREIGN KEY (truck_id) REFERENCES trucks(id), FOREIGN KEY (grain_type_id) REFERENCES grain_types(id), FOREIGN KEY (branch_id) REFERENCES branches(id), FOREIGN KEY (scale_id) REFERENCES scales(id));`,
		`CREATE TABLE IF NOT EXISTS weighings (id BIGINT AUTO_INCREMENT PRIMARY KEY, transaction_id BIGINT, scale_id BIGINT NOT NULL, truck_id BIGINT NOT NULL, grain_type_id BIGINT NOT NULL, branch_id BIGINT NOT NULL, tare_kg DOUBLE NOT NULL, gross_kg DOUBLE NOT NULL, net_kg DOUBLE NOT NULL, cost DOUBLE NOT NULL, recorded_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, FOREIGN KEY (transaction_id) REFERENCES transactions(id), FOREIGN KEY (scale_id) REFERENCES scales(id), FOREIGN KEY (truck_id) REFERENCES trucks(id), FOREIGN KEY (grain_type_id) REFERENCES grain_types(id), FOREIGN KEY (branch_id) REFERENCES branches(id));`,
	}
	for _, stmt := range schema {
		if _, err := r.db.Exec(stmt); err != nil {
			return fmt.Errorf("schema: %w", err)
		}
	}
	return nil
}

func (r *MySQLRepository) CreateTruck(truck *domain.Truck) error {
	res, err := r.db.Exec(`INSERT INTO DESAFIOSERASA.trucks (plate) VALUES (?)`, truck.Plate)
	if err != nil {
		return err
	}
	truck.ID, _ = res.LastInsertId()
	return nil
}

func (r *MySQLRepository) CreateGrainType(grain *domain.GrainType) error {
	res, err := r.db.Exec(`INSERT INTO DESAFIOSERASA.grain_types (name, purchase_price_per_ton, available_tons) VALUES (?, ?, ?)`, grain.Name, grain.PurchasePricePerTon, grain.AvailableTons)
	if err != nil {
		return err
	}
	grain.ID, _ = res.LastInsertId()
	return nil
}

func (r *MySQLRepository) CreateBranch(branch *domain.Branch) error {
	res, err := r.db.Exec(`INSERT INTO DESAFIOSERASA.branches (name, location) VALUES (?, ?)`, branch.Name, branch.Location)
	if err != nil {
		return err
	}
	branch.ID, _ = res.LastInsertId()
	return nil
}

func (r *MySQLRepository) CreateScale(scale *domain.Scale) error {
	res, err := r.db.Exec(`INSERT INTO DESAFIOSERASA.scales (branch_id, name, authorized, auth_token) VALUES (?, ?, ?, ?)`, scale.BranchID, scale.Name, scale.Authorized, scale.AuthToken)
	if err != nil {
		return err
	}
	scale.ID, _ = res.LastInsertId()
	return nil
}

func (r *MySQLRepository) CreateTransaction(tx *domain.Transaction) error {
	res, err := r.db.Exec(`INSERT INTO DESAFIOSERASA.transactions (truck_id, grain_type_id, branch_id, scale_id, tare_kg, status, start_time) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		tx.TruckID, tx.GrainTypeID, tx.BranchID, tx.ScaleID, tx.TareKg, tx.Status, tx.StartTime)
	if err != nil {
		return err
	}
	tx.ID, _ = res.LastInsertId()
	return nil
}

func (r *MySQLRepository) GetTruckByPlate(plate string) (*domain.Truck, error) {
	var t domain.Truck

	log.Printf("GetTruckByPlate: plate=%s", plate)

	err := r.db.QueryRow(`SELECT id, plate FROM DESAFIOSERASA.trucks WHERE plate = ?`, plate).Scan(&t.ID, &t.Plate)
	if err != nil {
		log.Printf("GetTruckByPlate: error=%v", err)
		return nil, err
	}
	return &t, nil
}

func (r *MySQLRepository) GetGrainTypeByID(id int64) (*domain.GrainType, error) {
	var g domain.GrainType
	err := r.db.QueryRow(`SELECT id, name, purchase_price_per_ton, available_tons FROM DESAFIOSERASA.grain_types WHERE id = ?`, id).Scan(&g.ID, &g.Name, &g.PurchasePricePerTon, &g.AvailableTons)
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *MySQLRepository) GetScaleByID(id int64) (*domain.Scale, error) {
	var s domain.Scale
	err := r.db.QueryRow(`SELECT id, branch_id, name, authorized, auth_token FROM DESAFIOSERASA.scales WHERE id = ?`, id).Scan(&s.ID, &s.BranchID, &s.Name, &s.Authorized, &s.AuthToken)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *MySQLRepository) GetScaleByToken(token string) (*domain.Scale, error) {
	var s domain.Scale
	err := r.db.QueryRow(`SELECT id, branch_id, name, authorized, auth_token FROM DESAFIOSERASA.scales WHERE auth_token = ?`, token).Scan(&s.ID, &s.BranchID, &s.Name, &s.Authorized, &s.AuthToken)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *MySQLRepository) GetBranchByID(id int64) (*domain.Branch, error) {
	var b domain.Branch
	err := r.db.QueryRow(`SELECT id, name, location FROM DESAFIOSERASA.branches WHERE id = ?`, id).Scan(&b.ID, &b.Name, &b.Location)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *MySQLRepository) SaveWeighing(w *domain.Weighing) error {
	res, err := r.db.Exec(`INSERT INTO DESAFIOSERASA.weighings (transaction_id, scale_id, truck_id, grain_type_id, branch_id, tare_kg, gross_kg, net_kg, cost, recorded_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		w.TransactionID, w.ScaleID, w.TruckID, w.GrainTypeID, w.BranchID, w.TareKg, w.GrossKg, w.NetKg, w.Cost, w.RecordedAt)
	if err != nil {
		return err
	}
	w.ID, _ = res.LastInsertId()
	return nil
}

func (r *MySQLRepository) UpdateTransaction(tx *domain.Transaction) error {
	_, err := r.db.Exec(`UPDATE DESAFIOSERASA.transactions SET scale_id = ?, gross_kg = ?, net_kg = ?, cost = ?, status = ?, end_time = ? WHERE id = ?`,
		tx.ScaleID, tx.GrossKg, tx.NetKg, tx.Cost, tx.Status, tx.EndTime, tx.ID)
	return err
}

func (r *MySQLRepository) GetOpenTransactionByTruck(truckID int64) (*domain.Transaction, error) {
	var tx domain.Transaction
	err := r.db.QueryRow(`SELECT id, truck_id, grain_type_id, branch_id, tare_kg, status, start_time
				FROM DESAFIOSERASA.transactions
			   WHERE truck_id = ?
			     AND status = 'OPEN'
		       ORDER BY start_time DESC LIMIT 1`, truckID).
		Scan(&tx.ID, &tx.TruckID, &tx.GrainTypeID, &tx.BranchID, &tx.TareKg, &tx.Status, &tx.StartTime)
	if err != nil {
		log.Printf("GetOpenTransactionByTruck: truck_id=%d error=%v", truckID, err)
		return nil, err
	}
	return &tx, nil
}

func (r *MySQLRepository) ListReports() ([]*domain.Weighing, error) {
	rows, err := r.db.Query(`SELECT id, transaction_id, scale_id, 
	                                truck_id, grain_type_id, branch_id, tare_kg, 
									gross_kg, net_kg, cost, recorded_at
	                           FROM DESAFIOSERASA.weighings 
							  ORDER BY recorded_at DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*domain.Weighing
	for rows.Next() {
		var w domain.Weighing
		if err := rows.Scan(&w.ID, &w.TransactionID, &w.ScaleID, &w.TruckID, &w.GrainTypeID, &w.BranchID, &w.TareKg, &w.GrossKg, &w.NetKg, &w.Cost, &w.RecordedAt); err != nil {
			return nil, err
		}
		results = append(results, &w)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return results, nil
}
