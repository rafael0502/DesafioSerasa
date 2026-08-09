package repository

import "github.com/rafael0502/DesafioSerasa/internal/domain"

type Repository interface {
	EnsureSchema() error
	CreateTruck(truck *domain.Truck) error
	CreateGrainType(grain *domain.GrainType) error
	CreateBranch(branch *domain.Branch) error
	CreateScale(scale *domain.Scale) error
	CreateTransaction(tx *domain.Transaction) error
	GetTruckByPlate(plate string) (*domain.Truck, error)
	GetGrainTypeByID(id int64) (*domain.GrainType, error)
	GetScaleByID(id int64) (*domain.Scale, error)
	GetScaleByToken(token string) (*domain.Scale, error)
	GetBranchByID(id int64) (*domain.Branch, error)
	SaveWeighing(w *domain.Weighing) error
	UpdateTransaction(tx *domain.Transaction) error
	GetOpenTransactionByTruck(truckID int64) (*domain.Transaction, error)
	ListReports() ([]*domain.Weighing, error)
}
