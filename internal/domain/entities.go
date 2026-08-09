package domain

import "time"

type Truck struct {
	ID    int64  `json:"id,omitempty"`
	Plate string `json:"plate"`
}

type GrainType struct {
	ID                  int64   `json:"id,omitempty"`
	Name                string  `json:"name"`
	PurchasePricePerTon float64 `json:"purchase_price_per_ton"`
	AvailableTons       float64 `json:"available_tons"`
}

type Branch struct {
	ID       int64  `json:"id,omitempty"`
	Name     string `json:"name"`
	Location string `json:"location"`
}

type Scale struct {
	ID         int64  `json:"id,omitempty"`
	BranchID   int64  `json:"branch_id"`
	Name       string `json:"name"`
	Authorized bool   `json:"authorized"`
	AuthToken  string `json:"auth_token"`
}

type Transaction struct {
	ID          int64     `json:"id,omitempty"`
	TruckID     int64     `json:"truck_id"`
	GrainTypeID int64     `json:"grain_type_id"`
	BranchID    int64     `json:"branch_id"`
	ScaleID     int64     `json:"scale_id,omitempty"`
	TareKg      float64   `json:"tare_kg"`
	GrossKg     float64   `json:"gross_kg,omitempty"`
	NetKg       float64   `json:"net_kg,omitempty"`
	Cost        float64   `json:"cost,omitempty"`
	Status      string    `json:"status"`
	StartTime   time.Time `json:"start_time,omitempty"`
	EndTime     time.Time `json:"end_time,omitempty"`
	CreatedAt   time.Time `json:"created_at,omitempty"`
}

type Weighing struct {
	ID            int64     `json:"id,omitempty"`
	TransactionID int64     `json:"transaction_id,omitempty"`
	ScaleID       int64     `json:"scale_id"`
	TruckID       int64     `json:"truck_id"`
	GrainTypeID   int64     `json:"grain_type_id"`
	BranchID      int64     `json:"branch_id"`
	TareKg        float64   `json:"tare_kg"`
	GrossKg       float64   `json:"gross_kg"`
	NetKg         float64   `json:"net_kg"`
	Cost          float64   `json:"cost"`
	RecordedAt    time.Time `json:"recorded_at,omitempty"`
}

type ScaleMeasurement struct {
	ID     string  `json:"id"`
	Plate  string  `json:"plate"`
	Weight float64 `json:"weight"`
}
