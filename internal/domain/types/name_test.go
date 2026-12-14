package types_test

import (
	"degops-svc-golden/internal/domain/types"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestName_ItShouldCreateAResource(t *testing.T) {
	validName := "John-Doe"

	sut, err := types.NewName(validName)

	assert.Nil(t, err)
	assert.NotNil(t, sut)
	assert.IsType(t, types.Name{}, sut)
}

func TestName_ItShouldResultAnErrorForAnInvalidName(t *testing.T) {
	invalidName := "an invalid name must be slug-formatted"

	sut, err := types.NewName(invalidName)

	assert.NotNil(t, err)
	assert.Equal(t, types.ErrInvalidName, err)
	assert.Zero(t, sut)
}

func TestName_ItShouldResultAnErrorForAnEmptyName(t *testing.T) {
	emptyName := ""

	sut, err := types.NewName(emptyName)

	assert.NotNil(t, err)
	assert.Equal(t, types.ErrInvalidName, err)
	assert.Zero(t, sut)
}
