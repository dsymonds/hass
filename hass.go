/*
Package hass provides a client for interacting with a Home Assistant interface.
*/
package hass

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
)

// https://developers.home-assistant.io/docs/api/rest/

type Client struct {
	// Addr is a host:port for the Home Assistant instance.
	// It must have the `api` integration enabled (https://www.home-assistant.io/integrations/api/).
	Addr string

	// Token is an access token for the Home Assistant interface.
	// Create a long-lived access token from your profile.
	// https://developers.home-assistant.io/docs/auth_api/#long-lived-access-token
	Token string
}

// RenderTemplate renders the given template on the Home Assistant instance.
func (h *Client) RenderTemplate(ctx context.Context, template string) (string, error) {
	treq := struct {
		Template string `json:"template"`
	}{Template: template}
	body, err := h.post(ctx, "/api/template", treq)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// FireEvent triggers a named event.
func (h *Client) FireEvent(ctx context.Context, eventType string, eventData any) error {
	body, err := h.post(ctx, "/api/events/"+url.PathEscape(eventType), eventData)
	if err != nil {
		return err
	}
	var resp struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return fmt.Errorf("decoding JSON response: %w", err)
	}
	//log.Printf("HASS event %s fired; HASS responded with %q", eventType, resp.Message)
	return nil
}

type StateValue struct {
	State      any               `json:"state"` // e.g. an int, or a string (or "on"/"off" for bools)
	Attributes map[string]string `json:"attributes"`
}

// SetState sets an entity's state.
func (h *Client) SetState(ctx context.Context, entityID string, value StateValue) error {
	body, err := h.post(ctx, "/api/states/"+url.PathEscape(entityID), value)
	if err != nil {
		return err
	}
	var resp json.RawMessage
	if err := json.Unmarshal(body, &resp); err != nil {
		return fmt.Errorf("decoding JSON response: %w", err)
	}
	//log.Printf("HASS state set; HASS responded with: %s", resp)
	return nil
}

func (h *Client) post(ctx context.Context, path string, treq any) ([]byte, error) {
	body, err := json.Marshal(treq)
	if err != nil {
		return nil, fmt.Errorf("marshaling JSON body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "http://"+h.Addr+path, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating HTTP request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+h.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("making HTTP request: %w", err)
	}
	respBody, err := ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("reading HTTP response body: %w", err)
	}
	if resp.StatusCode >= 300 {
		log.Printf("HASS error %s: [%s]", resp.Status, respBody)
		return nil, fmt.Errorf("non-2xx response: %s", resp.Status)
	}
	return respBody, nil
}
