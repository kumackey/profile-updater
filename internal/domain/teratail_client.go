package domain

import (
	"context"
	"errors"
)

var ErrTeratailRequestFailed = errors.New("teratail request failed")

type TeratailClient interface {
	FetchQuestionList(ctx context.Context, userID string, limit int) ([]TeratailQuestion, error)
}
