package filestorage

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/Luis97lol/microservices-sdk/core/requestbuilder"
)

type Config struct {
	BaseURL    string
	HTTPClient *http.Client
}

// Client exposes the operations supported by the file storage service.
type Client interface {
	Upload(context.Context, string, UploadRequest) (UploadResponse, error)
	Download(context.Context, string, string, string) (DownloadResponse, error)
	DeleteFile(context.Context, string, string, string) error
}

type client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(config Config) (Client, error) {
	baseURL := strings.TrimSpace(config.BaseURL)
	if baseURL == "" {
		return nil, &ConfigError{Field: "BaseURL", Err: errBaseURLRequired}
	}

	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, &ConfigError{Field: "BaseURL", Err: err}
	}
	if (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" ||
		parsedURL.RawQuery != "" || parsedURL.Fragment != "" {
		return nil, &ConfigError{
			Field: "BaseURL",
			Err:   fmt.Errorf("must be an absolute http(s) URL without query or fragment"),
		}
	}

	return &client{
		baseURL:    strings.TrimRight(parsedURL.String(), "/"),
		httpClient: config.HTTPClient,
	}, nil
}

func (c *client) requestBuilder(ctx context.Context, method, path, token, accept string) *requestbuilder.RequestBuilder {
	builder := requestbuilder.NewRequestBuilder().
		WithContext(ctx).
		WithMethod(method).
		WithURL(c.baseURL+path).
		WithHeader("Accept", accept)
	if token != "" {
		builder.WithHeader("Authorization", "Bearer "+token)
	}
	if c.httpClient != nil {
		builder.WithClient(c.httpClient)
	}
	return builder
}

var _ Client = (*client)(nil)

func fileRoute(module, action, fileID string) string {
	route := "/"
	if module != "" {
		route += url.PathEscape(module) + "/"
	}
	route += action
	if fileID != "" {
		route += "/" + url.PathEscape(fileID)
	}
	return route
}
