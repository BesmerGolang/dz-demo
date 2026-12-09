package external

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type CodeClient struct {
	URL    string
	APIKey string
}

func NewCodeClient(url, apikey string) *CodeClient {
	return &CodeClient{URL: url, APIKey: apikey}
}

func (c *CodeClient) Generate(phone string) (string, error) {
	reqBody := map[string]string{"phone": phone}
	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	url := fmt.Sprintf("%s/internal/code/generate", c.URL)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-KEY", c.APIKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Bad status %d", resp.StatusCode)
	}
	var resBody struct {
		SessionID string `json:"sessionId"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&resBody); err != nil {
		return "", err
	}

	return resBody.SessionID, nil
}
func (c *CodeClient) Verify(sessionID string, code int) (string, error) {
	reqBody := map[string]interface{}{"sessionId": sessionID, "code": code}
	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	url := fmt.Sprintf("%s/internal/code/verify", c.URL)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-KEY", c.APIKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", errors.New(string(bodyBytes))
	}

	var resBody struct {
		Phone string `json:"phone"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&resBody); err != nil {
		return "", err
	}

	return resBody.Phone, nil
}
