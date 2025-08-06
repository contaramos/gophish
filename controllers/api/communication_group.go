package api

import (
	"net/http"
	"strconv"

	ctx "github.com/gophish/gophish/context"
	log "github.com/gophish/gophish/logger"
	"github.com/gophish/gophish/models"
	"github.com/gophish/gophish/services"
	"github.com/gorilla/mux"
)

// CommunicationGroups returns a list of communication groups if requested via GET.
// If requested via POST, CommunicationGroups creates a new communication group and returns a reference to it.
func (as *Server) CommunicationGroups(w http.ResponseWriter, r *http.Request) {
	// Obtém o usuário do contexto
	user, err := models.GetUser(ctx.Get(r, "user_id").(int64))
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: "User not found"}, http.StatusUnauthorized)
		return
	}

	service := services.NewCommunicationGroupService()

	switch r.Method {
	case "GET":
		as.handleGetCommunicationGroups(w, service, user.CompanyID)
	case "POST":
		as.handleCreateCommunicationGroup(w, r, service, user)
	}
}

// handleGetCommunicationGroups lida com a requisição GET para listar grupos de comunicação
func (as *Server) handleGetCommunicationGroups(w http.ResponseWriter, service *services.CommunicationGroupService, companyID int64) {
	groups, err := service.GetAllCommunicationGroups(companyID)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusNotFound)
		return
	}
	JSONResponse(w, groups, http.StatusOK)
}

// handleCreateCommunicationGroup lida com a requisição POST para criar um novo grupo de comunicação
func (as *Server) handleCreateCommunicationGroup(w http.ResponseWriter, r *http.Request, service *services.CommunicationGroupService, user models.User) {
	group, err := service.CreateCommunicationGroup(r.Body, user.Id, user.CompanyID)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "Communication group name already in use" {
			status = http.StatusConflict
		}
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, status)
		return
	}
	JSONResponse(w, group, http.StatusCreated)
}

// CommunicationGroupsSummary returns a summary of the communication groups owned by the current user.
func (as *Server) CommunicationGroupsSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}

	// Obtém o usuário do contexto
	user, err := models.GetUser(ctx.Get(r, "user_id").(int64))
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: "User not found"}, http.StatusUnauthorized)
		return
	}

	service := services.NewCommunicationGroupService()
	summaries, err := service.GetCommunicationGroupSummaries(&user)
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
		return
	}

	JSONResponse(w, summaries, http.StatusOK)
}

// CommunicationGroup returns details about the requested communication group.
// If the communication group is not valid, CommunicationGroup returns null.
func (as *Server) CommunicationGroup(w http.ResponseWriter, r *http.Request) {
	// Obtém o usuário do contexto
	user, err := models.GetUser(ctx.Get(r, "user_id").(int64))
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: "User not found"}, http.StatusUnauthorized)
		return
	}

	// Obtém o ID do grupo da URL
	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "Invalid group ID"}, http.StatusBadRequest)
		return
	}

	service := services.NewCommunicationGroupService()

	switch r.Method {
	case "GET":
		as.handleGetCommunicationGroup(w, service, id, user.CompanyID)
	case "DELETE":
		as.handleDeleteCommunicationGroup(w, service, id, user.CompanyID)
	case "PUT":
		as.handleUpdateCommunicationGroup(w, r, service, id, user)
	default:
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
	}
}

// handleGetCommunicationGroup lida com a requisição GET para um grupo específico
func (as *Server) handleGetCommunicationGroup(w http.ResponseWriter, service *services.CommunicationGroupService, id, companyID int64) {
	group, err := service.GetCommunicationGroupByID(id, companyID)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusNotFound)
		return
	}
	JSONResponse(w, group, http.StatusOK)
}

// handleDeleteCommunicationGroup lida com a requisição DELETE para excluir um grupo
func (as *Server) handleDeleteCommunicationGroup(w http.ResponseWriter, service *services.CommunicationGroupService, id, companyID int64) {
	group, err := service.GetCommunicationGroupByID(id, companyID)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusNotFound)
		return
	}

	if err := service.DeleteCommunicationGroup(group); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
		return
	}

	JSONResponse(w, models.Response{Success: true, Message: "Communication group deleted successfully!"}, http.StatusOK)
}

// handleUpdateCommunicationGroup lida com a requisição PUT para atualizar um grupo
func (as *Server) handleUpdateCommunicationGroup(w http.ResponseWriter, r *http.Request, service *services.CommunicationGroupService, id int64, user models.User) {
	group, err := service.UpdateCommunicationGroup(r.Body, id, user.Id, user.CompanyID)
	if err != nil {
		log.Errorf("error updating communication group: %v", err)
		status := http.StatusBadRequest
		if err.Error() == "Error: /:id and communication_group_id mismatch" {
			status = http.StatusInternalServerError
		}
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, status)
		return
	}

	JSONResponse(w, group, http.StatusOK)
}

// CommunicationGroupSummary returns a summary of the communication groups owned by the current user.
func (as *Server) CommunicationGroupSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}

	// Obtém o usuário do contexto
	user, err := models.GetUser(ctx.Get(r, "user_id").(int64))
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: "User not found"}, http.StatusUnauthorized)
		return
	}

	// Obtém o ID do grupo da URL
	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "Invalid group ID"}, http.StatusBadRequest)
		return
	}

	service := services.NewCommunicationGroupService()
	summary, err := service.GetCommunicationGroupSummaryByID(id, user.CompanyID)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusNotFound)
		return
	}

	JSONResponse(w, summary, http.StatusOK)
}