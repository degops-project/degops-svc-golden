package models

import (
	"degops-svc-golden/internal/domain/types"
	"time"
)

type Change struct {
	Id          types.Id
	UserId      types.Id
	Name        types.Slug
	Description types.Description
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewChange(id, userId, name, description string) (Change, []error) {
	var errs []error
	validId, err := types.NewId(id)
	if err != nil {
		errs = append(errs, err)
	}

	validUserId, err := types.NewId(userId)
	if err != nil {
		errs = append(errs, err)
	}

	validName, err := types.NewSlug(name)
	if err != nil {
		errs = append(errs, err)
	}

	validDescription, err := types.NewDescription(description)
	if err != nil {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return Change{}, errs
	}

	return Change{
		Id:          validId,
		UserId:      validUserId,
		Name:        validName,
		Description: validDescription,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}, nil
}
