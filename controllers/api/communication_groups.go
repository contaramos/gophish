package api

import (
	"net/http"
	"strconv"

	CommunicationGroupService "github.com/gophish/gophish/controllers/api/services"
	"github.com/gophish/gophish/models"
	"github.com/gorilla/mux"
)

// CommunicationGroups returns a list of communication groups if requested via GET.
// If requested via POST, CommunicationGroups creates a new communication group and returns a reference to it.
func (as *Server) CommunicationGroups(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		response, message, statusCode := CommunicationGroupService.GetCommunicationGroups(r)
		if message != "" {
			JSONResponse(w, models.Response{Success: false, Message: message}, statusCode)
			return
		}
		JSONResponse(w, response, http.StatusOK)
		
	case http.MethodPost:
		response, message, statusCode := CommunicationGroupService.CreateCommunicationGroup(r)
		if message != "" {
			JSONResponse(w, models.Response{Success: false, Message: message}, statusCode)
			return
		}
		JSONResponse(w, response, http.StatusCreated)
		
	default:
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
	}
}

// CommunicationGroupsSummary returns a summary of the communication groups owned by the current user.
func (as *Server) CommunicationGroupsSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	
	response, message, statusCode := CommunicationGroupService.GetCommunicationGroupsSummary(r)
	if message != "" {
		JSONResponse(w, models.Response{Success: false, Message: message}, statusCode)
		return
	}
	JSONResponse(w, response, http.StatusOK)
}

// CommunicationGroup returns details about the requested communication group.
// If the communication group is not valid, CommunicationGroup returns null.
func (as *Server) CommunicationGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "Invalid communication group ID"}, http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		response, message, statusCode := CommunicationGroupService.GetCommunicationGroup(r, id)
		if message != "" {
			JSONResponse(w, models.Response{Success: false, Message: message}, statusCode)
			return
		}
		JSONResponse(w, response, http.StatusOK)
		
	case http.MethodDelete:
		response, message, statusCode := CommunicationGroupService.DeleteCommunicationGroup(r, id)
		if message != "" {
			JSONResponse(w, models.Response{Success: false, Message: message}, statusCode)
			return
		}
		JSONResponse(w, response, http.StatusOK)
		
	case http.MethodPut:
		response, message, statusCode := CommunicationGroupService.UpdateCommunicationGroup(r, id)
		if message != "" {
			JSONResponse(w, models.Response{Success: false, Message: message}, statusCode)
			return
		}
		JSONResponse(w, response, http.StatusOK)
		
	default:
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
	}
}

// CommunicationGroupSummary returns a summary of the communication groups owned by the current user.
func (as *Server) CommunicationGroupSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	
	response, message, statusCode := CommunicationGroupService.GetCommunicationGroupSummary(r)
	if message != "" {
		JSONResponse(w, models.Response{Success: false, Message: message}, statusCode)
		return
	}
	JSONResponse(w, response, http.StatusOK)
}