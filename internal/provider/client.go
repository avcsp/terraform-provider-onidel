package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const defaultBaseURL = "https://api.cloud.onidel.com"

type client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func newClient(baseURL, apiKey string) *client {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	return &client{
		baseURL:    baseURL,
		apiKey:     apiKey,
		httpClient: http.DefaultClient,
	}
}

type apiError struct {
	StatusCode int
	Body       string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("onidel api error: status %d: %s", e.StatusCode, e.Body)
}

func (c *client) do(ctx context.Context, method, path string, body any, out any) error {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encoding request body: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqBody)
	if err != nil {
		return fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("performing request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response body: %w", err)
	}

	if resp.StatusCode >= 300 {
		return &apiError{StatusCode: resp.StatusCode, Body: string(respBody)}
	}

	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("decoding response body: %w", err)
		}
	}

	return nil
}

// isNotFound reports whether err is an apiError with a 404 status.
func isNotFound(err error) bool {
	var apiErr *apiError
	if ok := asAPIError(err, &apiErr); ok {
		return apiErr.StatusCode == http.StatusNotFound
	}
	return false
}

func asAPIError(err error, target **apiError) bool {
	ae, ok := err.(*apiError)
	if !ok {
		return false
	}
	*target = ae
	return true
}

// VPC types

type vpcTeamRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type vpc struct {
	ID               string         `json:"id"`
	Name             string         `json:"name"`
	Description      string         `json:"description"`
	DateCreated      string         `json:"date_created"`
	Status           string         `json:"status"`
	Location         string         `json:"location"`
	V4Subnet         string         `json:"v4_subnet"`
	V4SubnetMask     flexibleString `json:"v4_subnet_mask"`
	OwnerTeam        vpcTeamRef     `json:"owner_team"`
	AttachedVMsCount int            `json:"attached_vms_count"`
}

// flexibleString unmarshals a JSON string or number into a Go string.
// Onidel's API is inconsistent about whether v4_subnet_mask is returned
// as a string (per their docs) or a number (observed in practice).
type flexibleString string

func (s *flexibleString) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) >= 2 && trimmed[0] == '"' && trimmed[len(trimmed)-1] == '"' {
		var str string
		if err := json.Unmarshal(trimmed, &str); err != nil {
			return err
		}
		*s = flexibleString(str)
		return nil
	}
	*s = flexibleString(trimmed)
	return nil
}

type vpcEnvelope struct {
	VPC vpc `json:"vpc"`
}

type createVPCRequest struct {
	TeamID       string `json:"team_id,omitempty"`
	Location     string `json:"location"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	V4Subnet     string `json:"v4_subnet"`
	V4SubnetMask string `json:"v4_subnet_mask"`
}

type updateVPCRequest struct {
	TeamID      string `json:"team_id,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (c *client) createVPC(ctx context.Context, req createVPCRequest) (*vpc, error) {
	var out vpcEnvelope
	if err := c.do(ctx, http.MethodPost, "/network/vpcs", req, &out); err != nil {
		return nil, err
	}
	return &out.VPC, nil
}

func (c *client) getVPC(ctx context.Context, id string) (*vpc, error) {
	var out vpcEnvelope
	if err := c.do(ctx, http.MethodGet, "/network/vpcs/"+id, nil, &out); err != nil {
		return nil, err
	}
	return &out.VPC, nil
}

// waitForVPC polls getVPC until it succeeds. Onidel's API returns 404 for a
// VPC's GET endpoint while it is still in "building" state immediately after
// creation, so a bare fetch right after create is not reliable.
func (c *client) waitForVPC(ctx context.Context, id string) (*vpc, error) {
	const (
		pollInterval = 5 * time.Second
		timeout      = 30 * time.Minute
	)

	deadline := time.Now().Add(timeout)
	for {
		v, err := c.getVPC(ctx, id)
		if err == nil {
			return v, nil
		}
		if !isNotFound(err) || time.Now().After(deadline) {
			return nil, err
		}

		timer := time.NewTimer(pollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}

func (c *client) updateVPC(ctx context.Context, id string, req updateVPCRequest) (*vpc, error) {
	var out vpcEnvelope
	if err := c.do(ctx, http.MethodPatch, "/network/vpcs/"+id, req, &out); err != nil {
		return nil, err
	}
	return &out.VPC, nil
}

func (c *client) deleteVPC(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/network/vpcs/"+id, nil, nil)
}

// SSH key types

type sshKey struct {
	ID      string `json:"id"`
	Created string `json:"created"`
	Name    string `json:"name"`
	SSHKey  string `json:"ssh_key"`
}

type sshKeyEnvelope struct {
	SSHKey sshKey `json:"ssh_key"`
}

type createSSHKeyRequest struct {
	TeamID string `json:"team_id,omitempty"`
	Name   string `json:"name"`
	SSHKey string `json:"ssh_key"`
}

type updateSSHKeyRequest struct {
	TeamID string `json:"team_id,omitempty"`
	Name   string `json:"name"`
	SSHKey string `json:"ssh_key"`
}

func (c *client) createSSHKey(ctx context.Context, req createSSHKeyRequest) (*sshKey, error) {
	var out sshKeyEnvelope
	if err := c.do(ctx, http.MethodPost, "/ssh_keys", req, &out); err != nil {
		return nil, err
	}
	return &out.SSHKey, nil
}

func (c *client) getSSHKey(ctx context.Context, id string) (*sshKey, error) {
	var out sshKeyEnvelope
	if err := c.do(ctx, http.MethodGet, "/ssh_keys/"+id, nil, &out); err != nil {
		return nil, err
	}
	return &out.SSHKey, nil
}

func (c *client) updateSSHKey(ctx context.Context, id string, req updateSSHKeyRequest) error {
	return c.do(ctx, http.MethodPatch, "/ssh_keys/"+id, req, nil)
}

func (c *client) deleteSSHKey(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/ssh_keys/"+id, nil, nil)
}
