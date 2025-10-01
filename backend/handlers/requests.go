package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"backend/database"
	"backend/models"
)

func HandleVacationRequests(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "POST":
		var req models.VacationRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
			fmt.Println("Error decoding vacation POST:", err)
			return
		}
		req.ID = uuid.NewString()
		req.CreatedAt = time.Now()
		req.Status = models.PENDING

		if err := database.DB.Create(&req).Error; err != nil {
			http.Error(w, fmt.Sprintf("Failed to save vacation request: %v", err), http.StatusInternalServerError)
			fmt.Println("Error saving vacation request:", err)
			return
		}
		fmt.Println("Vacation request saved:", req)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "Vacation request submitted successfully"})

	case "GET":
		var requests []models.VacationRequest
		if err := database.DB.Order("created_at desc").Find(&requests).Error; err != nil {
			http.Error(w, fmt.Sprintf("Failed to fetch vacation requests: %v", err), http.StatusInternalServerError)
			fmt.Println("Error fetching vacation requests:", err)
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"requests": requests})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func HandleFundRequests(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "POST":
		var req models.FundRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
			fmt.Println("Error decoding fund POST:", err)
			return
		}
		req.ID = uuid.NewString()
		req.CreatedAt = time.Now()
		req.Status = models.PENDING

		if err := database.DB.Create(&req).Error; err != nil {
			http.Error(w, fmt.Sprintf("Failed to save fund request: %v", err), http.StatusInternalServerError)
			fmt.Println("Error saving fund request:", err)
			return
		}
		fmt.Println("Fund request saved:", req)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "Fund request submitted successfully"})

	case "GET":
		var requests []models.FundRequest
		if err := database.DB.Order("created_at desc").Find(&requests).Error; err != nil {
			http.Error(w, fmt.Sprintf("Failed to fetch fund requests: %v", err), http.StatusInternalServerError)
			fmt.Println("Error fetching fund requests:", err)
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"requests": requests})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func HandleGeneralRequests(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "POST":
		var req models.GeneralRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
			fmt.Println("Error decoding general POST:", err)
			return
		}
		req.ID = uuid.NewString()
		req.CreatedAt = time.Now()
		req.Status = models.PENDING

		if err := database.DB.Create(&req).Error; err != nil {
			http.Error(w, fmt.Sprintf("Failed to save general request: %v", err), http.StatusInternalServerError)
			fmt.Println("Error saving general request:", err)
			return
		}
		fmt.Println("General request saved:", req)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "General request submitted successfully"})

	case "GET":
		var requests []models.GeneralRequest
		if err := database.DB.Order("created_at desc").Find(&requests).Error; err != nil {
			http.Error(w, fmt.Sprintf("Failed to fetch general requests: %v", err), http.StatusInternalServerError)
			fmt.Println("Error fetching general requests:", err)
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"requests": requests})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
