/*
Package jobtemplates provides a way to manipulate jobs templates for Ansible AAP
*/
package jobtemplates

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/btr1975/go-ansible-aap-api-client/pkg/connection"
	"github.com/btr1975/go-ansible-aap-api-client/pkg/dataconversion"
)

// JobTemplate represents an AAP job template
type JobTemplate struct {
	// The job template API URI.
	URI string
	// The connection used for API requests.
	connection connection.BasicConnection
	// The converter used for API responses.
	DataConversion dataconversion.DataConverterInterface
}

// NewJobTemplate creates a new job template instance
//
//	:param basicConnection: The basic connection to use
func NewJobTemplate(basicConnection connection.BasicConnection) *JobTemplate {
	return &JobTemplate{
		URI:            "job_templates/",
		connection:     basicConnection,
		DataConversion: dataconversion.NewDataConverter(),
	}
}

// GetAllJobTemplates gets all job templates
func (jobTemplate *JobTemplate) GetAllJobTemplates() (schemaResponse JobTemplateResponseSchema, err error) {
	schemaResponse = JobTemplateResponseSchema{}

	response, err := jobTemplate.connection.Get(jobTemplate.URI, nil)

	if err != nil {
		return schemaResponse, err
	}

	err = jobTemplate.DataConversion.ResponseBodyToStruct(&schemaResponse, *response)

	if err != nil {
		return schemaResponse, err
	}

	return schemaResponse, nil
}

// GetJobTemplate gets a job template by name
//
//	:param name: The name of the job template to get
func (jobTemplate *JobTemplate) GetJobTemplate(name string) (schemaResponse JobTemplateResponseSchema, err error) {
	schemaResponse = JobTemplateResponseSchema{}

	params := map[string]string{
		"name": name,
	}

	response, err := jobTemplate.connection.Get(jobTemplate.URI, params)

	if err != nil {
		return schemaResponse, err
	}

	err = jobTemplate.DataConversion.ResponseBodyToStruct(&schemaResponse, *response)

	if err != nil {
		return schemaResponse, err
	}

	return schemaResponse, nil
}

// GetJobTemplateID gets a job template ID by name
//
//	:param name: The name of the job template to get the ID for
func (jobTemplate *JobTemplate) GetJobTemplateID(name string) (id int32, err error) {
	schemaResponse, err := jobTemplate.GetJobTemplate(name)

	if err != nil {
		return 0, err
	}

	if len(schemaResponse.Results) == 0 {
		return 0, fmt.Errorf("no job template found with name %s", name)
	} else if len(schemaResponse.Results) > 1 {
		return 0, fmt.Errorf("more than one job template found with name %s", name)
	}

	return schemaResponse.Results[0].ID, nil
}

// LaunchJobTemplate launches a job template by ID
//
//	:param id: The ID of the job template to launch
//	:param launchData: The struct to use for the launch data
func (jobTemplate *JobTemplate) LaunchJobTemplate(
	id int32,
	launchData any,
) (schemaResponse JobTemplateResponseSingleSchema, err error) {
	return jobTemplate.LaunchJobTemplateContext(context.Background(), id, launchData)
}

// LaunchJobTemplateContext launches a job template by ID with a context.
//
//	:param ctx: The context to use for the request
//	:param id: The ID of the job template to launch
//	:param launchData: The struct to use for the launch data
func (jobTemplate *JobTemplate) LaunchJobTemplateContext(
	ctx context.Context,
	id int32,
	launchData any,
) (schemaResponse JobTemplateResponseSingleSchema, err error) {
	schemaResponse = JobTemplateResponseSingleSchema{}

	uri := fmt.Sprintf("%s%d/launch/", jobTemplate.URI, id)

	jsonData, err := json.Marshal(launchData)

	if err != nil {
		return schemaResponse, err
	}

	response, err := postWithContext(ctx, jobTemplate.connection, uri, jsonData)

	if err != nil {
		return schemaResponse, err
	}

	err = jobTemplate.DataConversion.ResponseBodyToStruct(&schemaResponse, *response)

	if err != nil {
		return schemaResponse, err
	}

	return schemaResponse, nil
}

// contextPoster is the context-aware subset of the connection interface.
type contextPoster interface {
	PostContext(context.Context, string, []byte) (*http.Response, error)
}

// postWithContext performs a POST request using context support when available.
//
//	:param ctx: The context to use for the request
//	:param basicConnection: The connection used for the request
//	:param uri: The URI to use
//	:param data: The data to send
func postWithContext(
	ctx context.Context,
	basicConnection connection.BasicConnection,
	uri string,
	data []byte,
) (*http.Response, error) {
	if contextConnection, ok := basicConnection.(contextPoster); ok {
		return contextConnection.PostContext(ctx, uri, data)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return basicConnection.Post(uri, data)
}
