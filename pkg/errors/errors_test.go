package errors

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAppError_Error(t *testing.T) {
	tests := []struct {
		name     string
		err      *AppError
		expected string
	}{
		{
			name: "error with message",
			err: &AppError{
				Err:     ErrNotFound,
				Message: "menu not found",
				Code:    404,
			},
			expected: "menu not found: resource not found",
		},
		{
			name: "error without message",
			err: &AppError{
				Err:     ErrInvalidInput,
				Message: "",
				Code:    400,
			},
			expected: "invalid input",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.err.Error())
		})
	}
}

func TestNotFound(t *testing.T) {
	err := NotFound("menu not found")
	assert.NotNil(t, err)
	assert.Equal(t, 404, err.Code)
	assert.Equal(t, "menu not found", err.Message)
	assert.Equal(t, ErrNotFound, err.Err)
}

func TestAlreadyExists(t *testing.T) {
	err := AlreadyExists("menu already exists")
	assert.NotNil(t, err)
	assert.Equal(t, 409, err.Code)
	assert.Equal(t, "menu already exists", err.Message)
	assert.Equal(t, ErrAlreadyExists, err.Err)
}

func TestInvalidInput(t *testing.T) {
	err := InvalidInput("invalid menu data")
	assert.NotNil(t, err)
	assert.Equal(t, 400, err.Code)
	assert.Equal(t, "invalid menu data", err.Message)
	assert.Equal(t, ErrInvalidInput, err.Err)
}

func TestInternalServer(t *testing.T) {
	err := InternalServer("internal error occurred")
	assert.NotNil(t, err)
	assert.Equal(t, 500, err.Code)
	assert.Equal(t, "internal error occurred", err.Message)
	assert.Equal(t, ErrInternalServer, err.Err)
}

func TestBadRequest(t *testing.T) {
	err := BadRequest("bad request")
	assert.NotNil(t, err)
	assert.Equal(t, 400, err.Code)
	assert.Equal(t, "bad request", err.Message)
	assert.Equal(t, ErrBadRequest, err.Err)
}
