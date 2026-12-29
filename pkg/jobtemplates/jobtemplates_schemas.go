package jobtemplates

// JobTemplateRequestSchema is the schema for a job template request.
type JobTemplateRequestSchema struct {
	// Name is the job template name.
	Name                            string `json:"name" yaml:"name"`
	// Description describes the job template.
	Description                     string `json:"description" yaml:"description"`
	// JobType is the job type.
	JobType                         string `json:"job_type" yaml:"job_type"`
	// Inventory is the inventory ID.
	Inventory                       int32  `json:"inventory" yaml:"inventory"`
	// Project is the project ID.
	Project                         int32  `json:"project" yaml:"project"`
	// Playbook is the playbook filename.
	Playbook                        string `json:"playbook" yaml:"playbook"`
	// ScmBranch is the source control branch.
	ScmBranch                       string `json:"scm_branch" yaml:"scm_branch"`
	// Forks is the number of forks.
	Forks                           int32  `json:"forks" yaml:"forks"`
	// Limit limits the hosts targeted by the job.
	Limit                           string `json:"limit" yaml:"limit"`
	// Verbosity is the Ansible verbosity level.
	Verbosity                       int32  `json:"verbosity" yaml:"verbosity"`
	// ExtraVars contains extra Ansible variables.
	ExtraVars                       string `json:"extra_vars" yaml:"extra_vars"`
	// JobTags contains the job tags.
	JobTags                         string `json:"job_tags" yaml:"job_tags"`
	// ForceHandlers controls whether handlers run after failures.
	ForceHandlers                   bool   `json:"force_handlers" yaml:"force_handlers"`
	// SkipTags contains tags excluded from the job.
	SkipTags                        string `json:"skip_tags" yaml:"skip_tags"`
	// StartAtTask is the task at which execution starts.
	StartAtTask                     string `json:"start_at_task" yaml:"start_at_task"`
	// Timeout is the job timeout.
	Timeout                         int32  `json:"timeout" yaml:"timeout"`
	// UseFactCache controls fact cache usage.
	UseFactCache                    bool   `json:"use_fact_cache" yaml:"use_fact_cache"`
	// ExecutionEnvironment is the execution environment ID.
	ExecutionEnvironment            string `json:"execution_environment" yaml:"execution_environment"`
	// HostConfigKey is the host configuration key.
	HostConfigKey                   string `json:"host_config_key" yaml:"host_config_key"`
	// AskScmBranchOnLaunch controls whether the SCM branch is requested at launch.
	AskScmBranchOnLaunch            bool   `json:"ask_scm_branch_on_launch" yaml:"ask_scm_branch_on_launch"`
	// AskDiffModeOnLaunch controls whether diff mode is requested at launch.
	AskDiffModeOnLaunch             bool   `json:"ask_diff_mode_on_launch" yaml:"ask_diff_mode_on_launch"`
	// AskVariablesOnLaunch controls whether variables are requested at launch.
	AskVariablesOnLaunch            bool   `json:"ask_variables_on_launch" yaml:"ask_variables_on_launch"`
	// AskLimitOnLaunch controls whether the limit is requested at launch.
	AskLimitOnLaunch                bool   `json:"ask_limit_on_launch" yaml:"ask_limit_on_launch"`
	// AskTagsOnLaunch controls whether tags are requested at launch.
	AskTagsOnLaunch                 bool   `json:"ask_tags_on_launch" yaml:"ask_tags_on_launch"`
	// AskSkipTagsOnLaunch controls whether skip tags are requested at launch.
	AskSkipTagsOnLaunch             bool   `json:"ask_skip_tags_on_launch" yaml:"ask_skip_tags_on_launch"`
	// AskJobTypeOnLaunch controls whether the job type is requested at launch.
	AskJobTypeOnLaunch              bool   `json:"ask_job_type_on_launch" yaml:"ask_job_type_on_launch"`
	// AskVerbosityOnLaunch controls whether verbosity is requested at launch.
	AskVerbosityOnLaunch            bool   `json:"ask_verbosity_on_launch" yaml:"ask_verbosity_on_launch"`
	// AskInventoryOnLaunch controls whether the inventory is requested at launch.
	AskInventoryOnLaunch            bool   `json:"ask_inventory_on_launch" yaml:"ask_inventory_on_launch"`
	// AskCredentialOnLaunch controls whether the credential is requested at launch.
	AskCredentialOnLaunch           bool   `json:"ask_credential_on_launch" yaml:"ask_credential_on_launch"`
	// AskExecutionEnvironmentOnLaunch controls whether the execution environment is requested.
	AskExecutionEnvironmentOnLaunch bool   `json:"ask_execution_environment_on_launch" yaml:"ask_execution_environment_on_launch"`
	// AskLabelsOnLaunch controls whether labels are requested at launch.
	AskLabelsOnLaunch               bool   `json:"ask_labels_on_launch" yaml:"ask_labels_on_launch"`
	// AskForksOnLaunch controls whether forks are requested at launch.
	AskForksOnLaunch                bool   `json:"ask_forks_on_launch" yaml:"ask_forks_on_launch"`
	// AskJobSliceCountOnLaunch controls whether job slice count is requested.
	AskJobSliceCountOnLaunch        bool   `json:"ask_job_slice_count_on_launch" yaml:"ask_job_slice_count_on_launch"`
	// AskTimeoutOnLaunch controls whether timeout is requested at launch.
	AskTimeoutOnLaunch              bool   `json:"ask_timeout_on_launch" yaml:"ask_timeout_on_launch"`
	// AskInstanceGroupsOnLaunch controls whether instance groups are requested.
	AskInstanceGroupsOnLaunch       bool   `json:"ask_instance_groups_on_launch" yaml:"ask_instance_groups_on_launch"`
	// SurveyEnabled indicates whether the survey is enabled.
	SurveyEnabled                   bool   `json:"survey_enabled" yaml:"survey_enabled"`
	// BecomeEnabled indicates whether privilege escalation is enabled.
	BecomeEnabled                   bool   `json:"become_enabled" yaml:"become_enabled"`
	// DiffMode indicates whether diff mode is enabled.
	DiffMode                        bool   `json:"diff_mode" yaml:"diff_mode"`
	// AllowSimultaneous indicates whether simultaneous jobs are allowed.
	AllowSimultaneous               bool   `json:"allow_simultaneous" yaml:"allow_simultaneous"`
	// JobSliceCount is the number of job slices.
	JobSliceCount                   int32  `json:"job_slice_count" yaml:"job_slice_count"`
	// WebhookService is the webhook service.
	WebhookService                  string `json:"webhook_service" yaml:"webhook_service"`
	// WebhookCredential is the webhook credential.
	WebhookCredential               string `json:"webhook_credential" yaml:"webhook_credential"`
	// PreventInstanceGroupFallback controls instance group fallback.
	PreventInstanceGroupFallback    bool   `json:"prevent_instance_group_fallback" yaml:"prevent_instance_group_fallback"`
}

// JobTemplateSimpleRequestSchema is the schema for a simple job templates request
type JobTemplateSimpleRequestSchema struct {
	// Inventory is the inventory ID.
	Inventory int32  `json:"inventory" yaml:"inventory"`
	// ExtraVars contains extra Ansible variables.
	ExtraVars string `json:"extra_vars" yaml:"extra_vars"`
}

// JobTemplateRelatedResponseSchema is the schema for the related section of a response
type JobTemplateRelatedResponseSchema struct {
	Labels                       string `json:"labels" yaml:"labels"`
	Inventory                    string `json:"inventory" yaml:"inventory"`
	Project                      string `json:"project" yaml:"project"`
	Organization                 string `json:"organization" yaml:"organization"`
	Credentials                  string `json:"credentials" yaml:"credentials"`
	LastJob                      string `json:"last_job" yaml:"last_job"`
	Jobs                         string `json:"jobs" yaml:"jobs"`
	Schedules                    string `json:"schedules" yaml:"schedules"`
	ActivityStream               string `json:"activity_stream" yaml:"activity_stream"`
	Launch                       string `json:"launch" yaml:"launch"`
	WebhookKey                   string `json:"webhook_key" yaml:"webhook_key"`
	WebhookReceiver              string `json:"webhook_receiver" yaml:"webhook_receiver"`
	NotificationTemplatesStarted string `json:"notification_templates_started" yaml:"notification_templates_started"`
	NotificationTemplatesSuccess string `json:"notification_templates_success" yaml:"notification_templates_success"`
	NotificationTemplatesError   string `json:"notification_templates_error" yaml:"notification_templates_error"`
	AccessList                   string `json:"access_list" yaml:"access_list"`
	SurveySpec                   string `json:"survey_spec" yaml:"survey_spec"`
	ObjectRoles                  string `json:"object_roles" yaml:"object_roles"`
	InstanceGroups               string `json:"instance_groups" yaml:"instance_groups"`
	SliceWorkflowJobs            string `json:"slice_workflow_jobs" yaml:"slice_workflow_jobs"`
	Copy                         string `json:"copy" yaml:"copy"`
}

// JobTemplateResponseSingleSchema is the schema for a single job template response item
type JobTemplateResponseSingleSchema struct {
	// ID is the job template ID.
	ID      int32                            `json:"id" yaml:"id"`
	// Type is the API resource type.
	Type    string                           `json:"type" yaml:"type"`
	// URL is the API resource URL.
	URL     string                           `json:"url" yaml:"url"`
	// Related contains related API resource URLs.
	Related JobTemplateRelatedResponseSchema `json:"related" yaml:"related"`
	// JobTemplateRequestSchema contains job template request fields.
	JobTemplateRequestSchema
	// Created is the creation timestamp.
	Created  string `json:"created" yaml:"created"`
	// Modified is the last modification timestamp.
	Modified string `json:"modified" yaml:"modified"`
}

// JobTemplateResponseSchema is the schema for a job template response.
type JobTemplateResponseSchema struct {
	// Count is the total result count.
	Count    int32                             `json:"count" yaml:"count"`
	// Next is the URL of the next page.
	Next     string                            `json:"next" yaml:"next"`
	// Previous is the URL of the previous page.
	Previous string                            `json:"previous" yaml:"previous"`
	// Results contains the job template results.
	Results  []JobTemplateResponseSingleSchema `json:"results" yaml:"results"`
}

// JobManagementPollCompletionResponseSchema is the schema for a job launch poll completion
type JobManagementPollCompletionResponseSchema struct {
	// Status is the final job status.
	Status string `json:"status" yaml:"status"`
	// JobID is the job ID.
	JobID  int32  `json:"job_id" yaml:"job_id"`
}
