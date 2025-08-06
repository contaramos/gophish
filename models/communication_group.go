package models

import (
	"errors"
	"time"

	log "github.com/gophish/gophish/logger"
	"github.com/jinzhu/gorm"
)

// CommunicationGroup contains the fields needed for communication groups
type CommunicationGroup struct {
	Id           int64     `json:"id"`
	UserId       int64     `json:"-"`
	CompanyID    int64     `json:"-"`
	Name         string    `json:"name"`
	ModifiedDate time.Time `json:"modified_date"`
}

// CommunicationGroupSummaries is a struct representing the overview of Communication Groups.
type CommunicationGroupSummaries struct {
	Total  int64                      `json:"total"`
	Groups []CommunicationGroupSummary `json:"groups"`
}

// CommunicationGroupSummary represents a summary of the CommunicationGroup model.
type CommunicationGroupSummary struct {
	Id           int64     `json:"id"`
	Name         string    `json:"name"`
	ModifiedDate time.Time `json:"modified_date"`
}

// ErrCommunicationGroupNameNotSpecified is thrown when a communication group name is not specified
var ErrCommunicationGroupNameNotSpecified = errors.New("Communication group name not specified")

// Validate performs validation on a communication group given by the user
func (cg *CommunicationGroup) Validate() error {
	switch {
	case cg.Name == "":
		return ErrCommunicationGroupNameNotSpecified
	}
	return nil
}

// GetCommunicationGroups returns the communication groups owned by the given company.
func GetCommunicationGroups(companyID int64) ([]CommunicationGroup, error) {
	cgs := []CommunicationGroup{}
	err := db.Where("company_id=?", companyID).Find(&cgs).Error
	if err != nil {
		log.Error(err)
		return cgs, err
	}
	return cgs, nil
}

// GetCommunicationGroupSummaries returns the summaries for the communication groups
// created by the given user.
func GetCommunicationGroupSummaries(user *User) (CommunicationGroupSummaries, error) {
	cgs := CommunicationGroupSummaries{}
	query := db.Table("communication_groups").Where("user_id=?", user.Id)
	err := query.Select("id, name, modified_date").Scan(&cgs.Groups).Error
	if err != nil {
		log.Error(err)
		return cgs, err
	}
	cgs.Total = int64(len(cgs.Groups))
	return cgs, nil
}

// GetCommunicationGroup returns the communication group, if it exists, specified by the given id and company_id.
func GetCommunicationGroup(id int64, companyID int64) (CommunicationGroup, error) {
	cg := CommunicationGroup{}
	err := db.Where("company_id=? and id=?", companyID, id).Find(&cg).Error
	if err != nil {
		log.Error(err)
		return cg, err
	}
	return cg, nil
}

// GetCommunicationGroupSummary returns the summary for the requested communication group
func GetCommunicationGroupSummary(id int64, companyID int64) (CommunicationGroupSummary, error) {
	cg := CommunicationGroupSummary{}
	query := db.Table("communication_groups").Where("company_id=? and id=?", companyID, id)
	err := query.Select("id, name, modified_date").Scan(&cg).Error
	if err != nil {
		log.Error(err)
		return cg, err
	}
	return cg, nil
}

// GetCommunicationGroupByName returns the communication group, if it exists, specified by the given name and company_id.
func GetCommunicationGroupByName(name string, companyID int64) (CommunicationGroup, error) {
	cg := CommunicationGroup{}
	err := db.Where("company_id=? and name=?", companyID, name).Find(&cg).Error
	if err != nil {
		log.Error(err)
		return cg, err
	}
	return cg, err
}

// PostCommunicationGroup creates a new communication group in the database.
func PostCommunicationGroup(cg *CommunicationGroup) error {
	if err := cg.Validate(); err != nil {
		return err
	}
	err := db.Save(cg).Error
	if err != nil {
		log.Error(err)
		return err
	}
	return nil
}

// PutCommunicationGroup updates the given communication group if found in the database.
func PutCommunicationGroup(cg *CommunicationGroup) error {
	if err := cg.Validate(); err != nil {
		return err
	}
	err := db.Save(cg).Error
	if err != nil {
		log.Error(err)
		return err
	}
	return nil
}

// DeleteCommunicationGroup deletes a given communication group by ID
func DeleteCommunicationGroup(cg *CommunicationGroup) error {
	err := db.Delete(cg).Error
	if err != nil {
		log.Error(err)
		return err
	}
	return err
}