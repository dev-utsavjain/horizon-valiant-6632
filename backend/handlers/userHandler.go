package handlers

import (
	"encoding/json"
	"net/http"

	"backend/db"
	"backend/models"
	"backend/utils"
	"backend/views"
)

func UpdateCurrentUser(w http.ResponseWriter, r *http.Request) {
	var req views.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	req.Email = utils.SanitizeString(req.Email)
	req.Name = utils.SanitizeString(req.Name)

	if req.Email != "" && !utils.IsValidEmail(req.Email) {
		utils.SendError(w, "Valid email is required", http.StatusBadRequest)
		return
	}

	// In a real implementation, extract user ID from JWT claims.
	// For now, we use a placeholder ID (1) for demonstration.
	userID := int64(1)

	var user models.User
	if err := db.DB.First(&user, userID).Error; err != nil {
		utils.SendError(w, "User not found", http.StatusNotFound)
		return
	}

	updates := map[string]interface{}{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Email != "" {
		updates["email"] = req.Email
	}

	if err := db.DB.Model(&user).Updates(updates).Error; err != nil {
		utils.SendError(w, "Failed to update user", http.StatusInternalServerError)
		return
	}

	utils.SendSuccess(w, views.UserResponse{
		ID:    int64(user.ID),
		Email: user.Email,
		Name:  user.Name,
		Role:  user.Role,
	})
}