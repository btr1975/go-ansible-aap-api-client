package projects

// ProjectRequestSchema is the schema for a project request
type ProjectRequestSchema struct {
	// Name is the project name.
	Name                          string `json:"name" yaml:"name"`
	// Description describes the project.
	Description                   string `json:"description" yaml:"description"`
	// LocalPath is the local project path.
	LocalPath                     string `json:"local_path" yaml:"local_path"`
	// ScmType is the source control type.
	ScmType                       string `json:"scm_type" yaml:"scm_type"`
	// ScmURL is the source control URL.
	ScmURL                        string `json:"scm_url" yaml:"scm_url"`
	// ScmBranch is the source control branch.
	ScmBranch                     string `json:"scm_branch" yaml:"scm_branch"`
	// ScmRefSpec is the source control refspec.
	ScmRefSpec                    string `json:"scm_refspec" yaml:"scm_refspec"`
	// ScmClean controls whether untracked files are removed.
	ScmClean                      bool   `json:"scm_clean" yaml:"scm_clean"`
	// ScmTrackSubmodules controls source control submodules.
	ScmTrackSubmodules            bool   `json:"scm_track_submodules" yaml:"scm_track_submodules"`
	// ScmDeleteOnUpdate controls whether files are deleted on update.
	ScmDeleteOnUpdate             bool   `json:"scm_delete_on_update" yaml:"scm_delete_on_update"`
	// Credential is the credential ID.
	Credential                    int32  `json:"credential" yaml:"credential"`
	// Timeout is the project operation timeout.
	Timeout                       int32  `json:"timeout" yaml:"timeout"`
	// Organization is the organization ID.
	Organization                  int32  `json:"organization" yaml:"organization"`
	// ScmUpdateOnLaunch controls source updates when launching.
	ScmUpdateOnLaunch             bool   `json:"scm_update_on_launch" yaml:"scm_update_on_launch"`
	// ScmUpdateCacheTimeout is the source update cache timeout.
	ScmUpdateCacheTimeout         int32  `json:"scm_update_cache_timeout" yaml:"scm_update_cache_timeout"`
	// AllowOverride controls whether project settings can be overridden.
	AllowOverride                 bool   `json:"allow_override" yaml:"allow_override"`
	// DefaultEnvironment is the default execution environment.
	DefaultEnvironment            string `json:"default_environment" yaml:"default_environment"`
	// SignatureValidationCredential is the signature validation credential ID.
	SignatureValidationCredential string `json:"signature_validation_credential" yaml:"signature_validation_credential"`
}

// ProjectRelatedResponseSchema is the schema for the related section of a response
type ProjectRelatedResponseSchema struct {
	CreatedBy                    string `json:"created_by" yaml:"created_by"`
	ModifiedBy                   string `json:"modified_by" yaml:"modified_by"`
	LastJob                      string `json:"last_job" yaml:"last_job"`
	Teams                        string `json:"teams" yaml:"teams"`
	Playbooks                    string `json:"playbooks" yaml:"playbooks"`
	InventoryFiles               string `json:"inventory_files" yaml:"inventory_files"`
	Update                       string `json:"update" yaml:"update"`
	ProjectUpdates               string `json:"project_updates" yaml:"project_updates"`
	ScmInventorySources          string `json:"scm_inventory_sources" yaml:"scm_inventory_sources"`
	Schedules                    string `json:"schedules" yaml:"schedules"`
	ActivityStream               string `json:"activity_stream" yaml:"activity_stream"`
	NotificationTemplatesStarted string `json:"notification_templates_started" yaml:"notification_templates_started"`
	NotificationTemplatesSuccess string `json:"notification_templates_success" yaml:"notification_templates_success"`
	NotificationTemplatesError   string `json:"notification_templates_error" yaml:"notification_templates_error"`
	AccessList                   string `json:"access_list" yaml:"access_list"`
	ObjectRoles                  string `json:"object_roles" yaml:"object_roles"`
	Copy                         string `json:"copy" yaml:"copy"`
	Organization                 string `json:"organization" yaml:"organization"`
	LastUpdate                   string `json:"last_update" yaml:"last_update"`
}

// ProjectResponseSingleSchema is the schema for a single project response item
type ProjectResponseSingleSchema struct {
	// ID is the project ID.
	ID      int32                        `json:"id" yaml:"id"`
	// Type is the API resource type.
	Type    string                       `json:"type" yaml:"type"`
	// URL is the API resource URL.
	URL     string                       `json:"url" yaml:"url"`
	// Related contains related API resource URLs.
	Related ProjectRelatedResponseSchema `json:"related" yaml:"related"`
	// ProjectRequestSchema contains project request fields.
	ProjectRequestSchema
	// Created is the creation timestamp.
	Created  string `json:"created" yaml:"created"`
	// Modified is the last modification timestamp.
	Modified string `json:"modified" yaml:"modified"`
}

// ProjectResponseSchema is the schema for a project response
type ProjectResponseSchema struct {
	// Count is the total result count.
	Count    int32                         `json:"count" yaml:"count"`
	// Next is the URL of the next page.
	Next     string                        `json:"next" yaml:"next"`
	// Previous is the URL of the previous page.
	Previous string                        `json:"previous" yaml:"previous"`
	// Results contains the project results.
	Results  []ProjectResponseSingleSchema `json:"results" yaml:"results"`
}
