package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/kumackey/profile-updater/internal/domain"
)

type TeratailAPIClient struct {
	client *http.Client
}

func NewTeratailAPIClient(client *http.Client) TeratailAPIClient {
	return TeratailAPIClient{client: client}
}

type teratailAPIQuestions struct {
	Questions []struct {
		ID        string    `json:"id"`
		Title     string    `json:"title"`
		CreatedAt time.Time `json:"created_at"`
	} `json:"questions"`
}

func (c TeratailAPIClient) FetchQuestionList(
	ctx context.Context,
	userID string,
	limit int,
) ([]domain.TeratailQuestion, error) {
	u, err := url.Parse("https://teratail.com/api/v1/users/")
	if err != nil {
		return nil, fmt.Errorf("failed to parse teratail url: %w", err)
	}
	u = u.JoinPath(url.PathEscape(userID), "questions")
	q := u.Query()
	q.Set("limit", strconv.Itoa(limit))
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to do request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	// 存在しないユーザでも500が返るため、ステータスコードからは原因を区別できない
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d (check user id)", domain.ErrTeratailRequestFailed, resp.StatusCode)
	}

	var data teratailAPIQuestions
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode teratail response: %w", err)
	}

	list := make([]domain.TeratailQuestion, 0, len(data.Questions))
	for _, question := range data.Questions {
		link := "https://teratail.com/questions/" + url.PathEscape(question.ID)
		list = append(list, domain.NewTeratailQuestion(question.Title, link, question.CreatedAt))
	}

	return list, nil
}
