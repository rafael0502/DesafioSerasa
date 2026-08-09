package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/rafael0502/DesafioSerasa/internal/domain"
	"github.com/rafael0502/DesafioSerasa/internal/repository"
	"github.com/rafael0502/DesafioSerasa/internal/service"
	"github.com/rafael0502/DesafioSerasa/internal/stabilization"
)

type Handler struct {
	repo     repository.Repository
	detector *stabilization.Detector
}

type measurementRequest struct {
	ID     string  `json:"id"`
	Plate  string  `json:"plate"`
	Weight float64 `json:"weight"`
}

type response struct {
	Message string `json:"message"`
}

func NewHandler(repo repository.Repository, detector *stabilization.Detector) *Handler {
	return &Handler{repo: repo, detector: detector}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func parseJSON(r *http.Request, out any) error {
	return json.NewDecoder(r.Body).Decode(out)
}

func (h *Handler) HandleMeasurement(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, response{Message: "method not allowed"})
		return
	}

	var req measurementRequest
	if err := parseJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, response{Message: "invalid payload"})
		return
	}

	if req.ID == "" || req.Plate == "" || req.Weight <= 0 {
		writeJSON(w, http.StatusBadRequest, response{Message: "id, plate and positive weight are required"})
		return
	}

	stable, average := h.detector.AddSample(req.ID, req.Plate, req.Weight)
	if !stable {
		writeJSON(w, http.StatusAccepted, response{Message: "weight not stable yet"})
		return
	}

	log.Printf("HandleMeasurement: plate=%s scale_id=%s weight=%f", req.Plate, req.ID, req.Weight)
	truck, err := h.repo.GetTruckByPlate(req.Plate)
	if err != nil {
		log.Printf("HandleMeasurement: truck lookup failed for plate=%s error=%v", req.Plate, err)
		writeJSON(w, http.StatusNotFound, response{Message: "truck not found"})
		return
	}

	tx, err := h.repo.GetOpenTransactionByTruck(truck.ID)
	if err != nil {
		log.Printf("HandleMeasurement: open transaction lookup failed for truck_id=%d error=%v", truck.ID, err)
		writeJSON(w, http.StatusNotFound, response{Message: "open transaction not found for truck"})
		return
	}

	scaleID, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, response{Message: "invalid scale id"})
		return
	}

	scale, err := h.repo.GetScaleByID(scaleID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, response{Message: "scale not found"})
		return
	}

	grain, err := h.repo.GetGrainTypeByID(tx.GrainTypeID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, response{Message: "grain type not found"})
		return
	}

	cost := service.CalculateCost(grain.PurchasePricePerTon, tx.TareKg, average, grain.AvailableTons)
	netKg := average - tx.TareKg
	if netKg < 0 {
		netKg = 0
	}

	tx.ScaleID = scale.ID
	tx.GrossKg = average
	tx.NetKg = netKg
	tx.Cost = cost
	tx.Status = "CLOSED"
	tx.EndTime = time.Now().UTC()
	if err := h.repo.UpdateTransaction(tx); err != nil {
		writeJSON(w, http.StatusInternalServerError, response{Message: "failed to finalize transaction"})
		return
	}

	weighing := &domain.Weighing{
		TransactionID: tx.ID,
		ScaleID:       scale.ID,
		TruckID:       truck.ID,
		GrainTypeID:   grain.ID,
		BranchID:      tx.BranchID,
		TareKg:        tx.TareKg,
		GrossKg:       average,
		NetKg:         netKg,
		Cost:          cost,
		RecordedAt:    time.Now().UTC(),
	}

	if err := h.repo.SaveWeighing(weighing); err != nil {
		writeJSON(w, http.StatusInternalServerError, response{Message: "failed to save weighing"})
		return
	}

	writeJSON(w, http.StatusOK, response{Message: "weighing recorded"})
}

func (h *Handler) ReportSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, response{Message: "method not allowed"})
		return
	}
	weighings, err := h.repo.ListReports()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, response{Message: "failed to load report"})
		return
	}
	writeJSON(w, http.StatusOK, weighings)
}
