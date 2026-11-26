package auth

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/Luis97lol/microservices-sdk/core/requestbuilder"
)

// Config contains the auth service settings. Values may be supplied from
// environment variables by the application that constructs the client.
type Config struct {
	BaseURL    string
	AppId      string
	HTTPClient *http.Client
}

// Client exposes the operations supported by the auth service.
type Client interface {
	Login(context.Context, CredentialsRequest) (TokenResponse, error)
	Register(context.Context, CredentialsRequest) (RegisterResponse, error)
	Validate(context.Context, string) (ValidateResponse, error)
	Current(context.Context, string) (ValidateResponse, error)
	Renew(context.Context, string) (TokenResponse, error)
	Logout(context.Context, string) (MessageResponse, error)
	DeleteUser(context.Context, string, DeleteUserRequest) (MessageResponse, error)
}

type client struct {
	baseURL    string
	appId      string
	httpClient *http.Client
}

// NewClient creates an auth client from explicit configuration.
func NewClient(config Config) (Client, error) {
	rawBaseURL := strings.TrimSpace(config.BaseURL)
	if rawBaseURL == "" {
		return nil, &ConfigError{Field: "BaseURL", Err: errBaseURLRequired}
	}
	if strings.TrimSpace(config.AppId) == "" {
		return nil, &ConfigError{Field: "AppId", Err: errAppIdRequired}
	}

	parsedURL, err := url.Parse(rawBaseURL)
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
		WithHeader("Accept", "application/json")
	if token != "" {
		builder.WithHeader("Authorization", "Bearer "+token)
	}
	if c.httpClient != nil {
		builder.WithClient(c.httpClient)
	}
	return builder
}

var _ Client = (*client)(nil)
