package handlers

import (
	"encoding/json"
	"net/http"

	"backend/utils"
	"backend/views"
)

func LogoutUser(w http.ResponseWriter, r *http.Request) {
	var req views.LogoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// For now, we simply return success. In a real implementation,
	// you would invalidate the token in a blacklist or similar mechanism.

	utils.SendSuccess(w, map[string]interface{}{
		"message": "Logged out successfully",
	})
}