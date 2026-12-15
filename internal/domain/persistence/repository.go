package persistence

import (
	"degops-svc-golden/internal/domain/models"
	"degops-svc-golden/internal/domain/types"
)

type Repository interface {
	Save(model *models.Change) error
	Update(model *models.Change) error
	Get(id *types.Id) (*models.Change, error)
	Delete(model *models.Change) error
	ListByUserId(userId *types.Id) ([]*models.Change, error)
}
