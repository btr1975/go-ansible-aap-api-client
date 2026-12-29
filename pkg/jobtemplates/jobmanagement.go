package jobtemplates

import (
	"context"
	"fmt"
	"time"

	"github.com/btr1975/go-ansible-aap-api-client/pkg/connection"
	"github.com/btr1975/go-ansible-aap-api-client/pkg/inventories"
	"github.com/btr1975/go-ansible-aap-api-client/pkg/jobs"
)

// JobManagement represents an AAP job management object
type JobManagement struct {
	// The job template client.
	jobTemplate *JobTemplate
	// The job client.
	job *jobs.Job
	// The ID of the current job.
	jobID int32
	// The name of the job template.
	jobTemplateName string
	// The ID of the job template.
	jobTemplateID int32
	// The name of the inventory.
	inventoryName string
	// The ID of the inventory.
	inventoryID int32
}

// PollOptions configures job completion polling.
type PollOptions struct {
	// Interval is the time to wait between status requests.
	Interval time.Duration
	// PrintStatus controls whether polling status is written to standard output.
	PrintStatus bool
}

// NewJobManagement creates a new job management instance
//
//	:param basicConnection: The basic connection to use
func NewJobManagement(
	basicConnection connection.BasicConnection,
	jobTemplateName string,
	inventoryName string,
) (*JobManagement, error) {
	inventory := inventories.NewInventory(basicConnection)
	inventoryID, err := inventory.GetInventoryID(inventoryName)

	if err != nil {
		return nil, err
	}

	jobTemplate := NewJobTemplate(basicConnection)

	jobTemplateID, err := jobTemplate.GetJobTemplateID(jobTemplateName)

	if err != nil {
		return nil, err
	}

	return &JobManagement{
		inventoryID:     inventoryID,
		jobTemplate:     jobTemplate,
		job:             jobs.NewJob(basicConnection),
		jobTemplateName: jobTemplateName,
		jobTemplateID:   jobTemplateID,
		inventoryName:   inventoryName,
	}, nil
}

// Run runs a job
//
//	:param launchData: The launch data
func (jobManagement *JobManagement) Run(launchData JobTemplateSimpleRequestSchema) (err error) {
	return jobManagement.RunContext(context.Background(), launchData)
}

// RunContext runs a job with a context.
//
//	:param ctx: The context to use for requests
//	:param launchData: The launch data
func (jobManagement *JobManagement) RunContext(
	ctx context.Context,
	launchData JobTemplateSimpleRequestSchema,
) (err error) {
	launchData.Inventory = jobManagement.inventoryID

	jobData, err := jobManagement.jobTemplate.LaunchJobTemplateContext(
		ctx,
		jobManagement.jobTemplateID,
		launchData,
	)

	if err != nil {
		return err
	}

	jobManagement.jobID = jobData.ID

	return nil

}

// PollCompletion runs a job and polls for completion
//
//	:param printStatus: Whether to print the status
//	:param launchData: The launch data
func (jobManagement *JobManagement) PollCompletion(
	printStatus bool,
	launchData JobTemplateSimpleRequestSchema,
) (completionResponse JobManagementPollCompletionResponseSchema, err error) {
	return jobManagement.PollCompletionContext(
		context.Background(),
		PollOptions{
			Interval:    5 * time.Second,
			PrintStatus: printStatus,
		},
		launchData,
	)
}

// PollCompletionContext runs a job and polls for completion with a context.
//
//	:param ctx: The context to use for requests and polling
//	:param options: The polling options
//	:param launchData: The launch data
func (jobManagement *JobManagement) PollCompletionContext(
	ctx context.Context,
	options PollOptions,
	launchData JobTemplateSimpleRequestSchema,
) (completionResponse JobManagementPollCompletionResponseSchema, err error) {
	if options.Interval <= 0 {
		options.Interval = 5 * time.Second
	}

	response := JobManagementPollCompletionResponseSchema{Status: "new", JobID: jobManagement.jobID}

	if jobManagement.jobID == 0 {

		err = jobManagement.RunContext(ctx, launchData)

		response.JobID = jobManagement.jobID

		if err != nil {
			return response, err
		}
	}

	if options.PrintStatus {
		fmt.Printf("Polling Job ID %d current status %s\n", response.JobID, response.Status)
	}

	for !isTerminalStatus(response.Status) {
		response.Status, err = jobManagement.job.GetJobStatusContext(ctx, response.JobID)

		if err != nil {
			return response, err
		}

		if options.PrintStatus {
			fmt.Printf("Polling Job ID %d current status %s\n", response.JobID, response.Status)
		}

		if isTerminalStatus(response.Status) {
			break
		}

		timer := time.NewTimer(options.Interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return response, ctx.Err()
		case <-timer.C:
		}
	}

	if options.PrintStatus {
		fmt.Printf("Polling Job ID %d completed status %s\n", response.JobID, response.Status)
	}

	return response, nil
}

// isTerminalStatus reports whether a job status means polling is complete.
func isTerminalStatus(status string) bool {
	switch status {
	case "successful", "failed", "error", "cancelled":
		return true
	default:
		return false
	}
}
