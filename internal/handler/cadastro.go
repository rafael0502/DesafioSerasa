package handler

import (
	"net/http"
	"time"

	"github.com/rafael0502/DesafioSerasa/internal/domain"
)

func (h *Handler) CreateTruck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, response{Message: "method not allowed"})
		return
	}

	var truck domain.Truck
	if err := parseJSON(r, &truck); err != nil {
		writeJSON(w, http.StatusBadRequest, response{Message: "invalid payload"})
		return
	}

	if truck.Plate == "" {
		writeJSON(w, http.StatusBadRequest, response{Message: "plate is required"})
		return
	}

	if err := h.repo.CreateTruck(&truck); err != nil {
		writeJSON(w, http.StatusInternalServerError, response{Message: "failed to create truck"})
		return
	}
	writeJSON(w, http.StatusCreated, truck)
}

func (h *Handler) CreateGrainType(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, response{Message: "method not allowed"})
		return
	}

	var grain domain.GrainType
	if err := parseJSON(r, &grain); err != nil {
		writeJSON(w, http.StatusBadRequest, response{Message: "invalid payload"})
		return
	}

	if grain.Name == "" || grain.PurchasePricePerTon <= 0 {
		writeJSON(w, http.StatusBadRequest, response{Message: "name and purchase price are required"})
		return
	}

	if err := h.repo.CreateGrainType(&grain); err != nil {
		writeJSON(w, http.StatusInternalServerError, response{Message: "failed to create grain type"})
		return
	}
	writeJSON(w, http.StatusCreated, grain)
}

func (h *Handler) CreateBranch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, response{Message: "method not allowed"})
		return
	}

	var branch domain.Branch
	if err := parseJSON(r, &branch); err != nil {
		writeJSON(w, http.StatusBadRequest, response{Message: "invalid payload"})
		return
	}

	if branch.Name == "" || branch.Location == "" {
		writeJSON(w, http.StatusBadRequest, response{Message: "name and location are required"})
		return
	}

	if err := h.repo.CreateBranch(&branch); err != nil {
		writeJSON(w, http.StatusInternalServerError, response{Message: "failed to create branch"})
		return
	}
	writeJSON(w, http.StatusCreated, branch)
}

func (h *Handler) CreateScale(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, response{Message: "method not allowed"})
		return
	}

	var scale domain.Scale
	if err := parseJSON(r, &scale); err != nil {
		writeJSON(w, http.StatusBadRequest, response{Message: "invalid payload"})
		return
	}

	if scale.BranchID == 0 || scale.Name == "" || scale.AuthToken == "" {
		writeJSON(w, http.StatusBadRequest, response{Message: "branch_id, name and auth_token are required"})
		return
	}

	scale.Authorized = true
	if err := h.repo.CreateScale(&scale); err != nil {
		writeJSON(w, http.StatusInternalServerError, response{Message: "failed to create scale"})
		return
	}
	writeJSON(w, http.StatusCreated, scale)
}

func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, response{Message: "method not allowed"})
		return
	}

	var tx domain.Transaction
	if err := parseJSON(r, &tx); err != nil {
		writeJSON(w, http.StatusBadRequest, response{Message: "invalid payload"})
		return
	}

	if tx.TruckID == 0 || tx.GrainTypeID == 0 || tx.BranchID == 0 || tx.TareKg < 0 {
		writeJSON(w, http.StatusBadRequest, response{Message: "truck_id, grain_type_id, branch_id and tare_kg are required"})
		return
	}

	tx.Status = "OPEN"
	tx.StartTime = time.Now().UTC()
	if err := h.repo.CreateTransaction(&tx); err != nil {
		writeJSON(w, http.StatusInternalServerError, response{Message: "failed to create transaction"})
		return
	}
	writeJSON(w, http.StatusCreated, tx)
}
