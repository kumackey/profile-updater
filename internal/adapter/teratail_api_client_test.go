package adapter

import (
	"context"
	"net/http"
	"testing"

	"github.com/kumackey/profile-updater/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestTeratailAPIClient_FetchQuestionList(t *testing.T) {
	c := NewTeratailAPIClient(&http.Client{})
	list, err := c.FetchQuestionList(context.Background(), "kumackey", 2)
	assert.Nil(t, err)
	assert.Len(t, list, 2)
}

func TestTeratailAPIClient_FetchQuestionList_Failed(t *testing.T) {
	c := NewTeratailAPIClient(&http.Client{})
	_, err := c.FetchQuestionList(context.Background(), "invalidinvalidusersampletest", 2)
	assert.ErrorIs(t, err, domain.ErrTeratailRequestFailed)
}
