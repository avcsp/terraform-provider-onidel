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

// requestTimeout bounds a single HTTP request. Without it, a stalled or
// dropped connection blocks forever (http.DefaultClient has no timeout),
// which silently defeats waitForVPC's own deadline logic since that logic
// never gets a chance to run while stuck inside a single blocked call.
const requestTimeout = 30 * time.Second

func newClient(baseURL, apiKey string) *client {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	return &client{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: requestTimeout,
		},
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

// Firewall types.
//
// Onidel's firewall endpoints have been observed to return misleading HTTP
// status codes (e.g. 401 on a POST that actually created the resource, 404
// on a DELETE that actually removed it) while the underlying mutation
// succeeds. Create/delete below always re-verify the real state via GET/list
// rather than trusting the mutation call's reported status code alone.

type firewallGroup struct {
	ID            string `json:"id"`
	Description   string `json:"description"`
	Created       string `json:"created"`
	Updated       string `json:"updated"`
	InstanceCount int    `json:"instance_count"`
	RuleCount     int    `json:"rule_count"`
}

type firewallGroupEnvelope struct {
	FirewallGroup firewallGroup `json:"firewall_group"`
}

type firewallGroupListEnvelope struct {
	FirewallGroups []firewallGroup `json:"firewall_groups"`
}

type createFirewallGroupRequest struct {
	TeamID      string `json:"team_id,omitempty"`
	Description string `json:"description"`
}

type updateFirewallGroupRequest struct {
	TeamID      string `json:"team_id,omitempty"`
	Description string `json:"description"`
}

func (c *client) createFirewallGroup(ctx context.Context, req createFirewallGroupRequest) (*firewallGroup, error) {
	var out firewallGroupEnvelope
	err := c.do(ctx, http.MethodPost, "/network/firewalls", req, &out)
	if err == nil && out.FirewallGroup.ID != "" {
		return &out.FirewallGroup, nil
	}

	// The create call errored or returned an empty body; check whether it
	// actually succeeded anyway before giving up.
	found, findErr := c.findFirewallGroupByDescription(ctx, req.Description)
	if findErr == nil && found != nil {
		return found, nil
	}
	if err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("firewall group create returned no id and could not be found afterward")
}

func (c *client) findFirewallGroupByDescription(ctx context.Context, description string) (*firewallGroup, error) {
	var out firewallGroupListEnvelope
	if err := c.do(ctx, http.MethodGet, "/network/firewalls", nil, &out); err != nil {
		return nil, err
	}
	for _, g := range out.FirewallGroups {
		if g.Description == description {
			return &g, nil
		}
	}
	return nil, nil
}

func (c *client) getFirewallGroup(ctx context.Context, id string) (*firewallGroup, error) {
	var out firewallGroupEnvelope
	if err := c.do(ctx, http.MethodGet, "/network/firewalls/"+id, nil, &out); err != nil {
		return nil, err
	}
	return &out.FirewallGroup, nil
}

func (c *client) updateFirewallGroup(ctx context.Context, id string, req updateFirewallGroupRequest) error {
	return c.do(ctx, http.MethodPut, "/network/firewalls/"+id, req, nil)
}

func (c *client) deleteFirewallGroup(ctx context.Context, id string) error {
	err := c.do(ctx, http.MethodDelete, "/network/firewalls/"+id, nil, nil)
	if err == nil {
		return nil
	}
	// Confirm whether it's actually gone before surfacing the error;
	// delete has been observed to report 404 despite succeeding.
	if _, getErr := c.getFirewallGroup(ctx, id); isNotFound(getErr) {
		return nil
	}
	return err
}

type firewallRule struct {
	ID         string `json:"id"`
	Group      string `json:"group"`
	IPType     string `json:"ip_type"`
	Action     string `json:"action"`
	Protocol   string `json:"protocol"`
	Port       string `json:"port"`
	Subnet     string `json:"subnet"`
	SubnetSize int    `json:"subnet_size"`
	Desc       string `json:"desc"`
}

type firewallRuleEnvelope struct {
	FirewallRule firewallRule `json:"firewall_rule"`
}

type firewallRuleListEnvelope struct {
	FirewallRules []firewallRule `json:"firewall_rules"`
}

type createFirewallRuleRequest struct {
	TeamID     string `json:"team_id,omitempty"`
	Protocol   string `json:"protocol"`
	Port       string `json:"port,omitempty"`
	Subnet     string `json:"subnet"`
	SubnetSize int    `json:"subnet_size"`
	Desc       string `json:"desc,omitempty"`
}

func (c *client) createFirewallRule(ctx context.Context, groupID string, req createFirewallRuleRequest) (*firewallRule, error) {
	var out firewallRuleEnvelope
	err := c.do(ctx, http.MethodPost, "/network/firewalls/"+groupID+"/rules", req, &out)
	if err == nil && out.FirewallRule.ID != "" {
		return &out.FirewallRule, nil
	}

	found, findErr := c.findFirewallRule(ctx, groupID, req)
	if findErr == nil && found != nil {
		return found, nil
	}
	if err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("firewall rule create returned no id and could not be found afterward")
}

func (c *client) findFirewallRule(ctx context.Context, groupID string, req createFirewallRuleRequest) (*firewallRule, error) {
	var out firewallRuleListEnvelope
	if err := c.do(ctx, http.MethodGet, "/network/firewalls/"+groupID+"/rules", nil, &out); err != nil {
		return nil, err
	}
	for _, r := range out.FirewallRules {
		if r.Protocol == req.Protocol && r.Port == req.Port && r.Subnet == req.Subnet && r.SubnetSize == req.SubnetSize {
			return &r, nil
		}
	}
	return nil, nil
}

func (c *client) getFirewallRule(ctx context.Context, groupID, ruleID string) (*firewallRule, error) {
	var out firewallRuleEnvelope
	if err := c.do(ctx, http.MethodGet, "/network/firewalls/"+groupID+"/rules/"+ruleID, nil, &out); err != nil {
		return nil, err
	}
	return &out.FirewallRule, nil
}

func (c *client) deleteFirewallRule(ctx context.Context, groupID, ruleID string) error {
	err := c.do(ctx, http.MethodDelete, "/network/firewalls/"+groupID+"/rules/"+ruleID, nil, nil)
	if err == nil {
		return nil
	}
	if _, getErr := c.getFirewallRule(ctx, groupID, ruleID); isNotFound(getErr) {
		return nil
	}
	return err
}

// Startup script types.

type startupScript struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Content     string `json:"content"`
	RawUserData bool   `json:"raw_user_data"`
	Created     string `json:"created"`
	Updated     string `json:"updated"`
}

type startupScriptEnvelope struct {
	Script startupScript `json:"script"`
}

type createStartupScriptRequest struct {
	TeamID      string `json:"team_id,omitempty"`
	Name        string `json:"name"`
	Content     string `json:"content"`
	RawUserData bool   `json:"raw_user_data"`
}

type updateStartupScriptRequest struct {
	TeamID      string `json:"team_id,omitempty"`
	Name        string `json:"name"`
	Content     string `json:"content"`
	RawUserData bool   `json:"raw_user_data"`
}

func (c *client) createStartupScript(ctx context.Context, req createStartupScriptRequest) (*startupScript, error) {
	var out startupScriptEnvelope
	if err := c.do(ctx, http.MethodPost, "/startup_scripts", req, &out); err != nil {
		return nil, err
	}
	return &out.Script, nil
}

func (c *client) getStartupScript(ctx context.Context, id string) (*startupScript, error) {
	var out startupScriptEnvelope
	if err := c.do(ctx, http.MethodGet, "/startup_scripts/"+id, nil, &out); err != nil {
		return nil, err
	}
	return &out.Script, nil
}

func (c *client) updateStartupScript(ctx context.Context, id string, req updateStartupScriptRequest) error {
	return c.do(ctx, http.MethodPatch, "/startup_scripts/"+id, req, nil)
}

func (c *client) deleteStartupScript(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/startup_scripts/"+id, nil, nil)
}

// Virtual machine types.

type vm struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	VCPU     int    `json:"vcpu"`
	RAM      int    `json:"ram"`
	Disk     int    `json:"disk"`
	MainIPv4 string `json:"main_ipv4"`
	MainIPv6 string `json:"main_ipv6"`
	Template string `json:"template"`
	// FirewallGroupID is a pointer because the API returns JSON null when
	// no firewall group is attached, which must be distinguished from an
	// empty string to match Terraform's null vs "" semantics.
	FirewallGroupID *string `json:"firewall_group_id"`
	Status          string  `json:"status"`
}

type createVMRequest struct {
	TeamID          string   `json:"team_id,omitempty"`
	Name            string   `json:"name"`
	PaymentCycle    string   `json:"payment_cycle"`
	InstanceType    string   `json:"instance_type"`
	Location        string   `json:"location"`
	CPU             int      `json:"cpu"`
	RAM             int      `json:"ram"`
	Disk            int      `json:"disk"`
	OS              int      `json:"os,omitempty"`
	SSHKeys         []string `json:"ssh_keys,omitempty"`
	VPCs            []string `json:"vpcs,omitempty"`
	FirewallGroupID string   `json:"firewall_group_id,omitempty"`
	StartupScriptID string   `json:"startup_script_id,omitempty"`
}

type renameVMRequest struct {
	TeamID string `json:"team_id,omitempty"`
	Name   string `json:"name"`
}

// createVMResponse is confirmed (live API) to return only the new VM's ID
// on create — not the full VM object despite the docs' example response.
type createVMResponse struct {
	InstanceID string `json:"instance_id"`
}

func (c *client) createVM(ctx context.Context, req createVMRequest) (string, error) {
	var out createVMResponse
	if err := c.do(ctx, http.MethodPost, "/vm", req, &out); err != nil {
		return "", err
	}
	return out.InstanceID, nil
}

func (c *client) getVM(ctx context.Context, id string) (*vm, error) {
	var out vm
	if err := c.do(ctx, http.MethodGet, "/vm/"+id, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// waitForVM polls getVM until it succeeds, mirroring waitForVPC: a VM's GET
// endpoint has been observed to 404 immediately after create while the VM
// is still being provisioned.
func (c *client) waitForVM(ctx context.Context, id string) (*vm, error) {
	const (
		pollInterval = 5 * time.Second
		timeout      = 30 * time.Minute
	)

	deadline := time.Now().Add(timeout)
	for {
		v, err := c.getVM(ctx, id)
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

func (c *client) renameVM(ctx context.Context, id string, req renameVMRequest) error {
	return c.do(ctx, http.MethodPatch, "/vm/"+id, req, nil)
}

func (c *client) deleteVM(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/vm/"+id, nil, nil)
}

// vmPrivateIP finds this VM's private address within a VPC by looking it
// up via the VPC's attached_vms list, since the VM's own GET response has
// no private-IP field.
func (c *client) vmPrivateIP(ctx context.Context, vpcID, vmID string) (string, error) {
	var out struct {
		VPC struct {
			AttachedVMs []struct {
				ID      string `json:"id"`
				Address string `json:"address"`
			} `json:"attached_vms"`
		} `json:"vpc"`
	}
	if err := c.do(ctx, http.MethodGet, "/network/vpcs/"+vpcID, nil, &out); err != nil {
		return "", err
	}
	for _, v := range out.VPC.AttachedVMs {
		if v.ID == vmID {
			return v.Address, nil
		}
	}
	return "", nil
}
