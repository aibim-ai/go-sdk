package aibim

import (
	"context"
)

// AuthClient provides authentication operations against the AIBIM API.
type AuthClient struct {
	http *httpClient
}

// Login authenticates with email and password, returning tokens and user info.
func (a *AuthClient) Login(ctx context.Context, email, password string) (map[string]interface{}, error) {
	body := map[string]string{
		"email":    email,
		"password": password,
	}
	var result map[string]interface{}
	if err := a.http.doJSON(ctx, "POST", "/api/v1/auth/login", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Register creates a new account with the given email, password, and tenant name.
func (a *AuthClient) Register(ctx context.Context, email, password, tenantName string) (map[string]interface{}, error) {
	body := map[string]string{
		"email":       email,
		"password":    password,
		"tenant_name": tenantName,
	}
	var result map[string]interface{}
	if err := a.http.doJSON(ctx, "POST", "/api/v1/auth/register", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Refresh exchanges a refresh token for a new access token.
func (a *AuthClient) Refresh(ctx context.Context, refreshToken string) (map[string]interface{}, error) {
	body := map[string]string{
		"refresh_token": refreshToken,
	}
	var result map[string]interface{}
	if err := a.http.doJSON(ctx, "POST", "/api/v1/auth/refresh", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Validate checks whether the current API key or token is valid.
func (a *AuthClient) Validate(ctx context.Context) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := a.http.doJSON(ctx, "POST", "/api/v1/auth/validate", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Me returns the authenticated user's profile information.
func (a *AuthClient) Me(ctx context.Context) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := a.http.doJSON(ctx, "GET", "/api/v1/auth/me", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
