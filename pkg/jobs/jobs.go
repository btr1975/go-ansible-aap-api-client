/*
Package jobs provides a way to manipulate jobs for Ansible AAP.
*/
package jobs

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/btr1975/go-ansible-aap-api-client/pkg/connection"
	"github.com/btr1975/go-ansible-aap-api-client/pkg/dataconversion"
)

// Job represents an AAP job
type Job struct {
	// The job API URI.
	URI string
	// The connection used for API requests.
	connection connection.BasicConnection
	// The converter used for API responses.
	DataConversion dataconversion.DataConverterInterface
}

// NewJob creates a new job instance
//
//	:param basicConnection: The basic connection to use
func NewJob(basicConnection connection.BasicConnection) *Job {
	return &Job{
		URI:            "jobs/",
		connection:     basicConnection,
		DataConversion: dataconversion.NewDataConverter(),
	}
}

// GetAllJobs gets all jobs.
func (job *Job) GetAllJobs() (schemaResponse JobResponseSchema, err error) {
	schemaResponse = JobResponseSchema{}

	response, err := job.connection.Get(job.URI, nil)

	if err != nil {
		return schemaResponse, err
	}

	err = job.DataConversion.ResponseBodyToStruct(&schemaResponse, *response)

	if err != nil {
		return schemaResponse, err
	}

	return schemaResponse, nil
}

// GetJob gets a job by ID
//
//	:param id: The ID of the job to get
func (job *Job) GetJob(id int32) (schemaResponse JobResponseSingleSchema, err error) {
	return job.GetJobContext(context.Background(), id)
}

// GetJobContext gets a job by ID with a context.
//
//	:param ctx: The context to use for the request
//	:param id: The ID of the job to get
func (job *Job) GetJobContext(
	ctx context.Context,
	id int32,
) (schemaResponse JobResponseSingleSchema, err error) {
	schemaResponse = JobResponseSingleSchema{}

	uri := fmt.Sprintf("%s%d/", job.URI, id)
	response, err := getWithContext(ctx, job.connection, uri)

	if err != nil {
		return schemaResponse, err
	}

	err = job.DataConversion.ResponseBodyToStruct(&schemaResponse, *response)

	if err != nil {
		return schemaResponse, err
	}

	return schemaResponse, nil
}

// GetJobStdOut gets the standard output of a job by ID
//
//	:param id: The ID of the job to get the standard output for
//	:param outputFormat: The format to get the output in ("txt", "json", "html")
func (job *Job) GetJobStdOut(id int32, outputFormat string) (response string, err error) {
	return job.GetJobStdOutContext(context.Background(), id, outputFormat)
}

// GetJobStdOutContext gets the standard output of a job by ID with a context.
//
//	:param ctx: The context to use for the request
//	:param id: The ID of the job to get the standard output for
//	:param outputFormat: The format to get the output in ("txt", "json", "html")
func (job *Job) GetJobStdOutContext(
	ctx context.Context,
	id int32,
	outputFormat string,
) (response string, err error) {
	params := map[string]string{
		"format": outputFormat,
	}

	uri := fmt.Sprintf("%s%d/stdout/", job.URI, id)

	resp, err := getWithContext(ctx, job.connection, uri, params)

	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil

}

// GetJobStatus gets the status of a job by ID
//
//	:param id: The ID of the job to get the status for
func (job *Job) GetJobStatus(id int32) (status string, err error) {
	return job.GetJobStatusContext(context.Background(), id)
}

// GetJobStatusContext gets the status of a job by ID with a context.
//
//	:param ctx: The context to use for the request
//	:param id: The ID of the job to get the status for
func (job *Job) GetJobStatusContext(ctx context.Context, id int32) (status string, err error) {
	response, err := job.GetJobContext(ctx, id)

	if err != nil {
		return "", err
	}

	if response.Status == "" {
		return "", fmt.Errorf("status not found for job %d", id)
	}

	return response.Status, nil
}

// contextGetter is the context-aware subset of the connection interface.
type contextGetter interface {
	GetContext(context.Context, string, map[string]string) (*http.Response, error)
}

// getWithContext performs a GET request using context support when available.
//
//	:param ctx: The context to use for the request
//	:param basicConnection: The connection used for the request
//	:param uri: The URI to use
//	:param params: Optional query parameters
func getWithContext(
	ctx context.Context,
	basicConnection connection.BasicConnection,
	uri string,
	params ...map[string]string,
) (*http.Response, error) {
	var query map[string]string
	if len(params) > 0 {
		query = params[0]
	}

	if contextConnection, ok := basicConnection.(contextGetter); ok {
		return contextConnection.GetContext(ctx, uri, query)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return basicConnection.Get(uri, query)
}
