package application

import (
	"degops-svc-golden/internal/domain/persistence"
	"degops-svc-golden/internal/domain/types"
	"time"
)

type UpdateUseCase struct {
	repository persistence.Repository
}

func NewUpdateUseCase(repository persistence.Repository) *UpdateUseCase {
	return &UpdateUseCase{
		repository: repository,
	}
}

func (c *UpdateUseCase) Execute(id, slug, description, tags string) error {
	validId, err := types.NewId(id)
	if err != nil {
		return err
	}
	resource, err := c.repository.Get(&validId)
	if err != nil {
		return err
	}
	resource.UpdatedAt = time.Now()

	validSlug, err := types.NewSlug(slug)
	if err != nil {
		return err
	}
	resource.Name = validSlug

	validDescription, err := types.NewDescription(description)
	if err != nil {
		return err
	}
	resource.Description = validDescription

	validTags, err := types.NewTags(tags)
	if err != nil {
		return err
	}
	resource.Tags = validTags

	if err := c.repository.Update(resource); err != nil {
		return err
	}

	return nil
}
