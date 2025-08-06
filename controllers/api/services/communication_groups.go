package services

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	ctx "github.com/gophish/gophish/context"
	log "github.com/gophish/gophish/logger"
	"github.com/gophish/gophish/models"
	"github.com/gorilla/mux"
	"github.com/jinzhu/gorm"
)

// ServiceResponse represents a standard service response
type ServiceResponse struct {
	Data       interface{}
	Message    string
	StatusCode int
}

// GetCommunicationGroups retrieves all communication groups for a user's company
func GetCommunicationGroups(r *http.Request) (interface{}, string, int) {
	user, err := getUserFromContext(r)
	if err != nil {
		log.Errorf("Failed to get user from context: %v", err)
		return nil, "User not found", http.StatusUnauthorized
	}

	gs, err := models.GetCommunicationGroups(user.CompanyID)
	if err != nil {
		log.Warnf("No communication groups found for company %d: %v", user.CompanyID, err)
		return nil, "No communication groups found", http.StatusNotFound
	}

	return gs, "", http.StatusOK
}

// CreateCommunicationGroup creates a new communication group
func CreateCommunicationGroup(r *http.Request) (interface{}, string, int) {
	user, err := getUserFromContext(r)
	if err != nil {
		log.Errorf("Failed to get user from context: %v", err)
		return nil, "User not found", http.StatusUnauthorized
	}

	var g models.CommunicationGroup
	if err := json.NewDecoder(r.Body).Decode(&g); err != nil {
		log.Errorf("Invalid JSON structure: %v", err)
		return nil, "Invalid JSON structure", http.StatusBadRequest
	}

	// Validate required fields
	if g.Name == "" {
		return nil, "Communication group name is required", http.StatusBadRequest
	}

	// Check if name already exists
	if _, err := models.GetCommunicationGroupByName(g.Name, user.CompanyID); err == nil {
		log.Warnf("Group name '%s' already exists for company %d", g.Name, user.CompanyID)
		return nil, "Communication group name already in use", http.StatusConflict
	} else if err != gorm.ErrRecordNotFound {
		log.Errorf("Error checking communication group name: %v", err)
		return nil, "Error validating communication group name", http.StatusInternalServerError
	}

	// Set metadata
	g.ModifiedDate = time.Now().UTC()
	g.UserId = user.Id
	g.CompanyID = user.CompanyID

	if err := models.PostCommunicationGroup(&g); err != nil {
		log.Errorf("Failed to create communication group: %v", err)
		return nil, "Error creating communication group", http.StatusInternalServerError
	}

	return g, "", http.StatusCreated
}

// GetCommunicationGroupsSummary retrieves a summary of communication groups
func GetCommunicationGroupsSummary(r *http.Request) (interface{}, string, int) {
	user, err := getUserFromContext(r)
	if err != nil {
		log.Errorf("Failed to get user from context: %v", err)
		return nil, "User not found", http.StatusUnauthorized
	}

	gs, err := models.GetCommunicationGroupSummaries(user)
	if err != nil {
		log.Errorf("Failed to get communication group summaries for company %d: %v", user.CompanyID, err)
		return nil, "Failed to retrieve communication group summaries", http.StatusInternalServerError
	}

	return gs, "", http.StatusOK
}

// GetCommunicationGroup retrieves a specific communication group by ID
func GetCommunicationGroup(r *http.Request, id int64) (interface{}, string, int) {
	user, err := getUserFromContext(r)
	if err != nil {
		log.Errorf("Failed to get user from context: %v", err)
		return nil, "User not found", http.StatusUnauthorized
	}

	g, err := models.GetCommunicationGroup(id, user.CompanyID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Warnf("Communication group with ID %d not found for company %d", id, user.CompanyID)
			return nil, "Communication group not found", http.StatusNotFound
		}
		log.Errorf("Error retrieving communication group with ID %d: %v", id, err)
		return nil, "Error retrieving communication group", http.StatusInternalServerError
	}

	return g, "", http.StatusOK
}

// DeleteCommunicationGroup deletes a specific communication group
func DeleteCommunicationGroup(r *http.Request, id int64) (interface{}, string, int) {
	user, err := getUserFromContext(r)
	if err != nil {
		log.Errorf("Failed to get user from context: %v", err)
		return nil, "User not found", http.StatusUnauthorized
	}

	g, err := models.GetCommunicationGroup(id, user.CompanyID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Warnf("Communication group with ID %d not found for company %d", id, user.CompanyID)
			return nil, "Communication group not found", http.StatusNotFound
		}
		log.Errorf("Error retrieving communication group with ID %d: %v", id, err)
		return nil, "Error retrieving communication group", http.StatusInternalServerError
	}

	if err := models.DeleteCommunicationGroup(&g); err != nil {
		log.Errorf("Error deleting communication group with ID %d: %v", id, err)
		return nil, "Error deleting communication group", http.StatusInternalServerError
	}

	return models.Response{Success: true, Message: "Communication group deleted successfully!"}, "", http.StatusOK
}

// UpdateCommunicationGroup updates a specific communication group
func UpdateCommunicationGroup(r *http.Request, id int64) (interface{}, string, int) {
	user, err := getUserFromContext(r)
	if err != nil {
		log.Errorf("Failed to get user from context: %v", err)
		return nil, "User not found", http.StatusUnauthorized
	}

	var g models.CommunicationGroup
	if err := json.NewDecoder(r.Body).Decode(&g); err != nil {
		log.Errorf("Failed to decode JSON body: %v", err)
		return nil, "Invalid JSON structure", http.StatusBadRequest
	}

	// Validate ID match
	if g.Id != id {
		log.Warnf("ID mismatch: URL id %d does not match JSON body id %d", id, g.Id)
		return nil, "Error: /:id and communication_group_id mismatch", http.StatusBadRequest
	}

	// Validate required fields
	if g.Name == "" {
		return nil, "Communication group name is required", http.StatusBadRequest
	}

	// Check if the group exists and belongs to the user's company
	existing, err := models.GetCommunicationGroup(id, user.CompanyID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, "Communication group not found", http.StatusNotFound
		}
		log.Errorf("Error retrieving communication group: %v", err)
		return nil, "Error retrieving communication group", http.StatusInternalServerError
	}

	// Set metadata
	g.ModifiedDate = time.Now().UTC()
	g.UserId = user.Id
	g.CompanyID = user.CompanyID

	// Preserve creation date if not provided
	if g.ModifiedDate.IsZero() {
		g.ModifiedDate = existing.ModifiedDate
	}

	if err := models.PutCommunicationGroup(&g); err != nil {
		log.Errorf("Failed to update communication group: %v", err)
		return nil, "Error updating communication group", http.StatusInternalServerError
	}

	return g, "", http.StatusOK
}

// GetCommunicationGroupSummary retrieves a summary of a specific communication group
func GetCommunicationGroupSummary(r *http.Request) (interface{}, string, int) {
	user, err := getUserFromContext(r)
	if err != nil {
		log.Errorf("Failed to get user from context: %v", err)
		return nil, "User not found", http.StatusUnauthorized
	}

	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		log.Errorf("Invalid communication group ID: %v", err)
		return nil, "Invalid communication group ID", http.StatusBadRequest
	}

	g, err := models.GetCommunicationGroupSummary(id, user.CompanyID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Warnf("Communication group summary not found for ID %d", id)
			return nil, "Communication group not found", http.StatusNotFound
		}
		log.Errorf("Error retrieving communication group summary for ID %d: %v", id, err)
		return nil, "Error retrieving communication group summary", http.StatusInternalServerError
	}

	return g, "", http.StatusOK
}

// getUserFromContext is a helper function to extract user from request context
func getUserFromContext(r *http.Request) (*models.User, error) {
	userID, ok := ctx.Get(r, "user_id").(int64)
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	
	return models.GetUser(userID)
}