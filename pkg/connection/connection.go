/*
Package connection provides an HTTP connection for Ansible AAP.
*/
package connection

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

// BasicConnection is the basic connection interface
type BasicConnection interface {
	// Get performs a GET request.
	Get(uri string, params map[string]string) (response *http.Response, err error)
	// GetFromRelated performs a GET request from a related response.
	GetFromRelated(uri string) (response *http.Response, err error)
	// Post performs a POST request.
	Post(uri string, data []byte) (response *http.Response, err error)
	// PostFromRelated performs a POST request from a related response.
	PostFromRelated(uri string, data []byte) (response *http.Response, err error)
	// Patch performs a PATCH request.
	Patch(uri string, data []byte) (response *http.Response, err error)
	// Delete performs a DELETE request.
	Delete(uri string, data []byte) (response *http.Response, err error)
}

// Connection is the basic connection
type Connection struct {
	// The base URL of the AAP server.
	BaseURL *url.URL
	// The username used for authentication.
	Username string
	// The password used for authentication.
	Password string
	// Whether TLS certificate verification is enabled.
	SSLVerify bool
	// The AAP API version path.
	APIVersion string
	// The HTTP headers applied to requests.
	Headers map[string]string
	// The transport used by the HTTP client.
	transport *http.Transport
	// The reusable HTTP client.
	client *http.Client
}

// ConnectionOptions configures an HTTP connection.
type ConnectionOptions struct {
	// HTTPClient overrides the default HTTP client.
	HTTPClient *http.Client
	// Timeout sets the default HTTP client timeout when HTTPClient is nil.
	Timeout time.Duration
}

// NewConnection creates a new connection
//
//	:param baseURL: The base URL of the AAP server
//	:param username: The username to use for authentication
//	:param password: The password to use for authentication
//	:param sslVerify: Whether to verify the SSL certificate
//	:param certPath: The path to the certificate to use for SSL verification
//	:param options: Optional HTTP client and timeout configuration
func NewConnection(
	baseURL string,
	username string,
	password string,
	sslVerify bool,
	certPath string,
	options ...ConnectionOptions,
) (*Connection, error) {
	baseURLParsed, err := url.Parse(baseURL)

	if err != nil {
		return nil, err
	}

	connection := &Connection{
		BaseURL:    baseURLParsed,
		Username:   username,
		Password:   password,
		SSLVerify:  sslVerify,
		APIVersion: "/api/v2",
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}

	tlsConfig, err := connection.createTLSConfig(sslVerify, certPath)

	if err != nil {
		return nil, err
	}

	connection.transport = &http.Transport{TLSClientConfig: tlsConfig}
	connection.client = &http.Client{
		Transport: connection.transport,
		Timeout:   10 * time.Second,
	}

	if len(options) > 0 {
		if options[0].HTTPClient != nil {
			connection.client = options[0].HTTPClient
		} else if options[0].Timeout > 0 {
			connection.client.Timeout = options[0].Timeout
		}
	}

	return connection, nil
}

// createTLSConfig creates a TLS config
//
//	:param sslVerify: Whether to verify the SSL certificate
//	:param certPath: The path to the certificate to use for SSL verification
func (connection *Connection) createTLSConfig(sslVerify bool, certPath string) (*tls.Config, error) {
	tlsConfig := &tls.Config{}

	if !sslVerify {
		tlsConfig.InsecureSkipVerify = true

	} else {
		tlsConfig.InsecureSkipVerify = false

		caPool, err := x509.SystemCertPool()
		if err != nil {
			return nil, fmt.Errorf("failed to load system cert pool: %v", err)
		}

		tlsConfig.RootCAs = caPool

		if certPath != "" {
			certData, err := os.ReadFile(certPath)
			if err != nil {
				return nil, err
			}

			clientCert, err := tls.X509KeyPair(certData, certData)
			if err != nil {
				return nil, fmt.Errorf("error parsing PEM into X509 key pair: %v", err)
			}

			tlsConfig.Certificates = []tls.Certificate{clientCert}
		}

	}

	return tlsConfig, nil
}

// createRequest creates a new request
//
//	:param method: The HTTP method to use
//	:param finalURL: The final URL to use
//	:param data: The data to send
func (connection *Connection) createRequest(method string, finalURL string, data *bytes.Buffer) (*http.Request, error) {
	return connection.createRequestWithContext(context.Background(), method, finalURL, data)
}

// createRequestWithContext creates a new request with a context.
//
//	:param ctx: The context to use for the request
//	:param method: The HTTP method to use
//	:param finalURL: The final URL to use
//	:param data: The data to send
func (connection *Connection) createRequestWithContext(
	ctx context.Context,
	method string,
	finalURL string,
	data *bytes.Buffer,
) (*http.Request, error) {
	var body io.Reader
	if data != nil {
		body = data
	}

	request, err := http.NewRequestWithContext(ctx, method, finalURL, body)
	if err != nil {
		return nil, err
	}

	for key, value := range connection.Headers {
		request.Header.Set(key, value)
	}

	request.SetBasicAuth(connection.Username, connection.Password)

	return request, nil
}

// do executes an HTTP request and validates the response status.
//
//	:param ctx: The context to use for the request
//	:param method: The HTTP method to use
//	:param finalURL: The final URL to use
//	:param data: The data to send
func (connection *Connection) do(
	ctx context.Context,
	method string,
	finalURL string,
	data []byte,
) (*http.Response, error) {
	var body *bytes.Buffer
	if data != nil {
		body = bytes.NewBuffer(data)
	}

	request, err := connection.createRequestWithContext(ctx, method, finalURL, body)
	if err != nil {
		return nil, err
	}

	response, err := connection.client.Do(request)
	if err != nil {
		return nil, err
	}

	if !connection.checkOK(response) {
		defer response.Body.Close()
		body, readErr := io.ReadAll(response.Body)
		if readErr != nil {
			return nil, fmt.Errorf(
				"error %s response code %d: %w",
				method,
				response.StatusCode,
				readErr,
			)
		}

		return nil, fmt.Errorf(
			"error %s response code %d, detail: %s",
			method,
			response.StatusCode,
			string(body),
		)
	}

	return response, nil
}

// checkOK checks if the response is OK
//
//	:param response: The response to check
func (connection *Connection) checkOK(response *http.Response) bool {
	if response.StatusCode >= 200 && response.StatusCode < 300 {
		return true
	}

	return false
}

// buildURL builds a request URL with query parameters.
//
//	:param uri: The URI to use
//	:param params: The parameters to add
func (connection *Connection) buildURL(uri string, params map[string]string) string {
	finalURL := connection.BaseURL.JoinPath(connection.APIVersion, uri)
	q := finalURL.Query()
	for key, value := range params {
		q.Set(key, value)
	}
	finalURL.RawQuery = q.Encode()

	return finalURL.String()
}

// removeQueryParams removes query parameters
//
//	:param theURL: The URL to remove the query parameters from
//	:param params: The query parameters to remove
func (connection *Connection) removeQueryParams(theURL string, params ...string) (string, error) {
	a, err := url.Parse(theURL)
	if err != nil {
		return "", fmt.Errorf("parse URL %q: %w", theURL, err)
	}

	q := a.Query()
	for _, value := range params {
		q.Del(value)
	}
	a.RawQuery = q.Encode()

	return a.String(), nil
}

// Get performs a GET request
//
//	:param uri: The URI to use
//	:param params: The parameters to pass
func (connection *Connection) Get(uri string, params map[string]string) (response *http.Response, err error) {
	return connection.GetContext(context.Background(), uri, params)
}

// GetContext performs a GET request with a context.
//
//	:param ctx: The context to use for the request
//	:param uri: The URI to use
//	:param params: The parameters to pass
func (connection *Connection) GetContext(
	ctx context.Context,
	uri string,
	params map[string]string,
) (*http.Response, error) {
	finalURL := connection.buildURL(uri, params)
	return connection.do(ctx, http.MethodGet, finalURL, nil)
}

// GetFromRelated performs a GET request from a related response
//
//	:param uri: The URI to use
func (connection *Connection) GetFromRelated(uri string) (response *http.Response, err error) {
	return connection.GetFromRelatedContext(context.Background(), uri)
}

// GetFromRelatedContext performs a GET request from a related response with a context.
//
//	:param ctx: The context to use for the request
//	:param uri: The URI to use
func (connection *Connection) GetFromRelatedContext(ctx context.Context, uri string) (*http.Response, error) {
	finalURL, err := connection.removeQueryParams(
		connection.BaseURL.JoinPath(uri).String(),
		"name",
	)
	if err != nil {
		return nil, err
	}

	return connection.do(ctx, http.MethodGet, finalURL, nil)
}

// Post performs a POST request
//
//	:param uri: The URI to use
//	:param data: The data to POST
func (connection *Connection) Post(uri string, data []byte) (response *http.Response, err error) {
	return connection.PostContext(context.Background(), uri, data)
}

// PostContext performs a POST request with a context.
//
//	:param ctx: The context to use for the request
//	:param uri: The URI to use
//	:param data: The data to POST
func (connection *Connection) PostContext(ctx context.Context, uri string, data []byte) (*http.Response, error) {
	finalURL := connection.BaseURL.JoinPath(connection.APIVersion, uri)
	return connection.do(ctx, http.MethodPost, finalURL.String(), data)
}

// PostFromRelated performs a POST request from a related response
//
//	:param uri: The URI to use
//	:param data: The data to POST
func (connection *Connection) PostFromRelated(uri string, data []byte) (response *http.Response, err error) {
	return connection.PostFromRelatedContext(context.Background(), uri, data)
}

// PostFromRelatedContext performs a related POST request with a context.
//
//	:param ctx: The context to use for the request
//	:param uri: The URI to use
//	:param data: The data to POST
func (connection *Connection) PostFromRelatedContext(
	ctx context.Context,
	uri string,
	data []byte,
) (*http.Response, error) {
	finalURL := connection.BaseURL.JoinPath(uri)
	return connection.do(ctx, http.MethodPost, finalURL.String(), data)
}

// Patch performs a PATCH request
//
//	:param uri: The URI to use
//	:param data: The data to PATCH
func (connection *Connection) Patch(uri string, data []byte) (response *http.Response, err error) {
	return connection.PatchContext(context.Background(), uri, data)
}

// PatchContext performs a PATCH request with a context.
//
//	:param ctx: The context to use for the request
//	:param uri: The URI to use
//	:param data: The data to PATCH
func (connection *Connection) PatchContext(ctx context.Context, uri string, data []byte) (*http.Response, error) {
	finalURL := connection.BaseURL.JoinPath(connection.APIVersion, uri)
	return connection.do(ctx, http.MethodPatch, finalURL.String(), data)
}

// Delete performs a DELETE request
//
//	:param uri: The URI to use
//	:param data: The data to DELETE
func (connection *Connection) Delete(uri string, data []byte) (response *http.Response, err error) {
	return connection.DeleteContext(context.Background(), uri, data)
}

// DeleteContext performs a DELETE request with a context.
//
//	:param ctx: The context to use for the request
//	:param uri: The URI to use
//	:param data: The data to DELETE
func (connection *Connection) DeleteContext(ctx context.Context, uri string, data []byte) (*http.Response, error) {
	finalURL := connection.BaseURL.JoinPath(connection.APIVersion, uri)
	return connection.do(ctx, http.MethodDelete, finalURL.String(), data)
}
