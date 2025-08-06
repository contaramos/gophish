package services

import (
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/gophish/gophish/models"
	"github.com/jinzhu/gorm"
)

// CommunicationGroupService contém a lógica de negócio para CommunicationGroups
type CommunicationGroupService struct{}

// NewCommunicationGroupService cria uma nova instância do service
func NewCommunicationGroupService() *CommunicationGroupService {
	return &CommunicationGroupService{}
}

// GetAllCommunicationGroups retorna todos os grupos de comunicação de uma empresa
func (s *CommunicationGroupService) GetAllCommunicationGroups(companyID int64) ([]models.CommunicationGroup, error) {
	groups, err := models.GetCommunicationGroups(companyID)
	if err != nil {
		return nil, errors.New("No communication groups found")
	}
	return groups, nil
}

// CreateCommunicationGroup cria um novo grupo de comunicação
func (s *CommunicationGroupService) CreateCommunicationGroup(body io.Reader, userID, companyID int64) (*models.CommunicationGroup, error) {
	var group models.CommunicationGroup
	
	// Decodifica o JSON do request
	if err := json.NewDecoder(body).Decode(&group); err != nil {
		return nil, errors.New("Invalid JSON structure")
	}

	// Verifica se já existe um grupo com o mesmo nome
	_, err := models.GetCommunicationGroupByName(group.Name, companyID)
	if err != gorm.ErrRecordNotFound {
		return nil, errors.New("Communication group name already in use")
	}

	// Define os campos necessários
	group.ModifiedDate = time.Now().UTC()
	group.UserId = userID
	group.CompanyID = companyID

	// Salva no banco de dados
	if err := models.PostCommunicationGroup(&group); err != nil {
		return nil, err
	}

	return &group, nil
}

// GetCommunicationGroupSummaries retorna um resumo dos grupos de comunicação
func (s *CommunicationGroupService) GetCommunicationGroupSummaries(user *models.User) (models.CommunicationGroupSummaries, error) {
	summaries, err := models.GetCommunicationGroupSummaries(user)
	if err != nil {
		return models.CommunicationGroupSummaries{}, err
	}
	return summaries, nil
}

// GetCommunicationGroupByID retorna um grupo de comunicação específico
func (s *CommunicationGroupService) GetCommunicationGroupByID(id, companyID int64) (*models.CommunicationGroup, error) {
	group, err := models.GetCommunicationGroup(id, companyID)
	if err != nil {
		return nil, errors.New("Communication group not found")
	}
	return &group, nil
}

// DeleteCommunicationGroup exclui um grupo de comunicação
func (s *CommunicationGroupService) DeleteCommunicationGroup(group *models.CommunicationGroup) error {
	if err := models.DeleteCommunicationGroup(group); err != nil {
		return errors.New("Error deleting communication group")
	}
	return nil
}

// UpdateCommunicationGroup atualiza um grupo de comunicação existente
func (s *CommunicationGroupService) UpdateCommunicationGroup(body io.Reader, id, userID, companyID int64) (*models.CommunicationGroup, error) {
	var group models.CommunicationGroup
	
	// Decodifica o JSON do request
	if err := json.NewDecoder(body).Decode(&group); err != nil {
		return nil, err
	}

	// Verifica se o ID do grupo corresponde ao ID da URL
	if group.Id != id {
		return nil, errors.New("Error: /:id and communication_group_id mismatch")
	}

	// Define os campos necessários
	group.ModifiedDate = time.Now().UTC()
	group.UserId = userID
	group.CompanyID = companyID

	// Atualiza no banco de dados
	if err := models.PutCommunicationGroup(&group); err != nil {
		return nil, err
	}

	return &group, nil
}

// GetCommunicationGroupSummaryByID retorna um resumo de um grupo específico
func (s *CommunicationGroupService) GetCommunicationGroupSummaryByID(id, companyID int64) (*models.CommunicationGroupSummary, error) {
	summary, err := models.GetCommunicationGroupSummary(id, companyID)
	if err != nil {
		return nil, errors.New("Communication group not found")
	}
	return &summary, nil
}