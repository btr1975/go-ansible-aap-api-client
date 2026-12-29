package jobs

// JobRelatedResponseSchema is the schema for the related section of a response
type JobRelatedResponseSchema struct {
	CreatedBy            string `json:"created_by" yaml:"created_by"`
	Labels               string `json:"labels" yaml:"labels"`
	Inventory            string `json:"inventory" yaml:"inventory"`
	Project              string `json:"project" yaml:"project"`
	Organization         string `json:"organization" yaml:"organization"`
	Credentials          string `json:"credentials" yaml:"credentials"`
	UnifiedJobTemplate   string `json:"unified_job_template" yaml:"unified_job_template"`
	StdOut               string `json:"stdout" yaml:"stdout"`
	ExecutionEnvironment string `json:"execution_environment" yaml:"execution_environment"`
	JobEvents            string `json:"job_events" yaml:"job_events"`
	JobHostSummaries     string `json:"job_host_summaries" yaml:"job_host_summaries"`
	ActivityStream       string `json:"activity_stream" yaml:"activity_stream"`
	Notifications        string `json:"notifications" yaml:"notifications"`
	CreateSchedule       string `json:"create_schedule" yaml:"create_schedule"`
	JobTemplate          string `json:"job_template" yaml:"job_template"`
	Cancel               string `json:"cancel" yaml:"cancel"`
	Relaunch             string `json:"relaunch" yaml:"relaunch"`
}

// JobResponseSingleSchema is the schema for a single job response item
type JobResponseSingleSchema struct {
	// ID is the job ID.
	ID                   int32                    `json:"id" yaml:"id"`
	// Type is the API resource type.
	Type                 string                   `json:"type" yaml:"type"`
	// URL is the API resource URL.
	URL                  string                   `json:"url" yaml:"url"`
	// Related contains related API resource URLs.
	Related              JobRelatedResponseSchema `json:"related" yaml:"related"`
	// Created is the creation timestamp.
	Created              string                   `json:"created" yaml:"created"`
	// Modified is the last modification timestamp.
	Modified             string                   `json:"modified" yaml:"modified"`
	// Name is the job name.
	Name                 string                   `json:"name" yaml:"name"`
	// Description describes the job.
	Description          string                   `json:"description" yaml:"description"`
	// UnifiedJobTemplate is the unified job template ID.
	UnifiedJobTemplate   int32                    `json:"unified_job_template" yaml:"unified_job_template"`
	// LaunchType is the launch type.
	LaunchType           string                   `json:"launch_type" yaml:"launch_type"`
	// Status is the job status.
	Status               string                   `json:"status" yaml:"status"`
	// ExecutionEnvironment is the execution environment ID.
	ExecutionEnvironment int32                    `json:"execution_environment" yaml:"execution_environment"`
	// Failed indicates whether the job failed.
	Failed               bool                     `json:"failed" yaml:"failed"`
	// Started is the start timestamp.
	Started              string                   `json:"started" yaml:"started"`
	// Finished is the completion timestamp.
	Finished             string                   `json:"finished" yaml:"finished"`
	// CanceledOn is the cancellation timestamp.
	CanceledOn           string                   `json:"canceled_on" yaml:"canceled_on"`
	// Elapsed is the elapsed execution time.
	Elapsed              float32                  `json:"elapsed" yaml:"elapsed"`
	// JobExplanation contains the job explanation.
	JobExplanation       string                   `json:"job_explanation" yaml:"job_explanation"`
	// ExecutionNode is the execution node name.
	ExecutionNode        string                   `json:"execution_node" yaml:"execution_node"`
	// ControllerNode is the controller node name.
	ControllerNode       string                   `json:"controller_node" yaml:"controller_node"`
}

// JobResponseSchema is the schema for a job response.
type JobResponseSchema struct {
	// Count is the total result count.
	Count    int32                     `json:"count" yaml:"count"`
	// Next is the URL of the next page.
	Next     string                    `json:"next" yaml:"next"`
	// Previous is the URL of the previous page.
	Previous string                    `json:"previous" yaml:"previous"`
	// Results contains the job results.
	Results  []JobResponseSingleSchema `json:"results" yaml:"results"`
}
