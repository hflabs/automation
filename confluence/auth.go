package confluence

import (
	"context"
	"fmt"
	"strings"

	"github.com/carlmjohnson/requests"
)

func (c *confluence) request() *requests.Builder {
	return requests.New().Bearer(c.token)
}

func (c *confluence) currentUsername(ctx context.Context) (string, error) {
	var user User
	endpoint := strings.TrimSuffix(c.baseUrl, "/content") + "/user/current"
	if err := c.request().BaseURL(endpoint).ToJSON(&user).AddValidator(validateStatus).Fetch(ctx); err != nil {
		return "", err
	}
	if user.Username == "" {
		return "", fmt.Errorf("current username is empty")
	}
	return user.Username, nil
}
