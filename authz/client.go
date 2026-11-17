package authz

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
	AppId      string
	HTTPClient *http.Client
}

// Client exposes the operations supported by the authorization service.
type Client interface {
	AddPermission(context.Context, PermissionScoped) (OperationResponse, error)
	VerifyPermission(context.Context, string, VerifyPermissionRequest) (OperationResponse, error)
	CheckPermission(context.Context, PermissionScoped) (OperationResponse, error)
	RemovePermission(context.Context, PermissionScoped) (OperationResponse, error)
}

type client struct {
	baseURL    string
	appId      string
	httpClient *http.Client
}

func NewClient(config Config) (Client, error) {
	baseURL := strings.TrimSpace(config.BaseURL)
	if baseURL == "" {
		return nil, &ConfigError{Field: "BaseURL", Err: errBaseURLRequired}
	}
	if strings.TrimSpace(config.AppId) == "" {
		return nil, &ConfigError{Field: "AppId", Err: errAppIdRequired}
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
		appId:      config.AppId,
		httpClient: config.HTTPClient,
	}, nil
}

func (c *client) requestBuilder(ctx context.Context, method, path, token string) *requestbuilder.RequestBuilder {
	builder := requestbuilder.NewRequestBuilder().
		WithContext(ctx).
		WithMethod(method).
		WithURL(c.baseURL+path).
		WithHeader("Accept", "text/plain")
	if token != "" {
		builder.WithHeader("Authorization", "Bearer "+token)
	}
	if c.httpClient != nil {
		builder.WithClient(c.httpClient)
	}
	return builder
}

var _ Client = (*client)(nil)
