package inventories

import "github.com/btr1975/go-ansible-aap-api-client/pkg/hosts"

// InventoryRequestSchema is the schema for an inventory request
type InventoryRequestSchema struct {
	// Name is the inventory name.
	Name                         string `json:"name" yaml:"name"`
	// Description describes the inventory.
	Description                  string `json:"description" yaml:"description"`
	// Organization is the organization ID.
	Organization                 int32  `json:"organization" yaml:"organization"`
	// Kind is the inventory kind.
	Kind                         string `json:"kind" yaml:"kind"`
	// HostFilter filters hosts included in the inventory.
	HostFilter                   string `json:"host_filter" yaml:"host_filter"`
	// Variables contains inventory variables.
	Variables                    string `json:"variables" yaml:"variables"`
	// PreventInstanceGroupFallback controls instance group fallback.
	PreventInstanceGroupFallback bool   `json:"prevent_instance_group_fallback" yaml:"prevent_instance_group_fallback"`
}

// InventoryHostRequestSchema is the schema for an inventory host request
type InventoryHostRequestSchema struct {
	// Name is the host name.
	Name        string            `json:"name" yaml:"name"`
	// Description describes the host.
	Description string            `json:"description" yaml:"description"`
	// Enabled controls whether the host is enabled.
	Enabled     bool              `json:"enabled" yaml:"enabled"`
	// InstanceID is the instance identifier.
	InstanceID  string            `json:"instance_id" yaml:"instance_id"`
	// Variables contains host variables.
	Variables   map[string]string `json:"variables" yaml:"variables"`
}

// InventoryRelatedResponseSchema is the schema for the related section of a response
type InventoryRelatedResponseSchema struct {
	Hosts                  string `json:"hosts" yaml:"hosts"`
	VariableData           string `json:"variable_data" yaml:"variable_data"`
	Script                 string `json:"script" yaml:"script"`
	ActivityStream         string `json:"activity_stream" yaml:"activity_stream"`
	JobTemplates           string `json:"job_templates" yaml:"job_templates"`
	AdHocCommands          string `json:"ad_hoc_commands" yaml:"ad_hoc_commands"`
	AccessList             string `json:"access_list" yaml:"access_list"`
	ObjectRoles            string `json:"object_roles" yaml:"object_roles"`
	InstanceGroups         string `json:"instance_groups" yaml:"instance_groups"`
	Copy                   string `json:"copy" yaml:"copy"`
	Labels                 string `json:"labels" yaml:"labels"`
	Groups                 string `json:"groups" yaml:"groups"`
	RootGroups             string `json:"root_groups" yaml:"root_groups"`
	UpdateInventorySources string `json:"update_inventory_sources" yaml:"update_inventory_sources"`
	InventorySources       string `json:"inventory_sources" yaml:"inventory_sources"`
	Tree                   string `json:"tree" yaml:"tree"`
	Organization           string `json:"organization" yaml:"organization"`
}

// InventoryResponseSingleSchema is the schema for a single inventory response item
type InventoryResponseSingleSchema struct {
	// ID is the inventory ID.
	ID      int32                          `json:"id" yaml:"id"`
	// Type is the API resource type.
	Type    string                         `json:"type" yaml:"type"`
	// URL is the API resource URL.
	URL     string                         `json:"url" yaml:"url"`
	// Related contains related API resource URLs.
	Related InventoryRelatedResponseSchema `json:"related" yaml:"related"`
	// InventoryRequestSchema contains inventory request fields.
	InventoryRequestSchema
	// Created is the creation timestamp.
	Created                      string `json:"created" yaml:"created"`
	// Modified is the last modification timestamp.
	Modified                     string `json:"modified" yaml:"modified"`
	// HasActiveFailures indicates whether active failures exist.
	HasActiveFailures            bool   `json:"has_active_failures" yaml:"has_active_failures"`
	// TotalHosts is the total host count.
	TotalHosts                   int32  `json:"total_hosts" yaml:"total_hosts"`
	// HostsWithActiveFailures is the count of hosts with active failures.
	HostsWithActiveFailures      int32  `json:"hosts_with_active_failures" yaml:"hosts_with_active_failures"`
	// TotalGroups is the total group count.
	TotalGroups                  int32  `json:"total_groups" yaml:"total_groups"`
	// HasInventorySources indicates whether inventory sources exist.
	HasInventorySources          bool   `json:"has_inventory_sources" yaml:"has_inventory_sources"`
	// TotalInventorySources is the total inventory source count.
	TotalInventorySources        int32  `json:"total_inventory_sources" yaml:"total_inventory_sources"`
	// InventorySourcesWithFailures is the count of failed inventory sources.
	InventorySourcesWithFailures int32  `json:"inventory_sources_with_failures" yaml:"inventory_sources_with_failures"`
	// PendingDeletion indicates whether deletion is pending.
	PendingDeletion              bool   `json:"pending_deletion" yaml:"pending_deletion"`
}

// InventoryResponseSchema is the schema for an inventory response
type InventoryResponseSchema struct {
	// Count is the total result count.
	Count    int32                           `json:"count" yaml:"count"`
	// Next is the URL of the next page.
	Next     string                          `json:"next" yaml:"next"`
	// Previous is the URL of the previous page.
	Previous string                          `json:"previous" yaml:"previous"`
	// Results contains the inventory results.
	Results  []InventoryResponseSingleSchema `json:"results" yaml:"results"`
}

// CustomGroupHostSchema is the schema for a custom group host
type CustomGroupHostSchema struct {
	// GroupName is the custom group name.
	GroupName string
	// Host is the host to add to the group.
	Host      hosts.HostRequestSchema
}

// CustomGroupsIDSchema is the schema for a custom groups IDs
type CustomGroupsIDSchema struct {
	// GroupName is the custom group name.
	GroupName string
	// GroupID is the custom group ID.
	GroupID   int32
}
