package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"kuske/internal/port"
)

type API struct {
	baseURL string
	token   string
	http    *http.Client
}

func New(baseURL, token string) *API {
	return &API{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		http: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

func (c *API) UserRepository() *UserRepository {
	return &UserRepository{api: c}
}

func (c *API) TaskRepository() *TaskRepository {
	return &TaskRepository{api: c}
}

func (c *API) TaskService() *TaskService {
	return &TaskService{api: c}
}

func (c *API) AppSettingsService() *AppSettingsService {
	return &AppSettingsService{api: c}
}

func (c *API) do(ctx context.Context, method, path string, in, out any, expected ...int) error {
	var body io.Reader
	if in != nil {
		payload, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("X-Internal-Token", c.token)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if !statusExpected(res.StatusCode, expected) {
		payload, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		err := fmt.Errorf("internal api %s %s: status %d: %s", method, path, res.StatusCode, strings.TrimSpace(string(payload)))
		if res.StatusCode == http.StatusNotFound {
			return fmt.Errorf("%w: %v", port.ErrNotFound, err)
		}
		return err
	}

	if out == nil {
		return nil
	}
	return json.NewDecoder(res.Body).Decode(out)
}

func statusExpected(status int, expected []int) bool {
	if len(expected) == 0 {
		return status >= 200 && status < 300
	}
	for _, code := range expected {
		if status == code {
			return true
		}
	}
	return false
}
