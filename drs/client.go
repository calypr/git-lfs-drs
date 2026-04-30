package drs

import (
	"context"
	"errors"
)

// DrsObject matches the OpenAPI DRS object schema.
type DrsObject struct {
	ID               string         `json:"id"`
	Name             string         `json:"name,omitempty"`
	SelfURI          string         `json:"self_uri"`
	Size             int64          `json:"size"`
	CreatedTime      string         `json:"created_time,omitempty"`
	Checksums        []Checksum     `json:"checksums"`
	AccessMethods    []AccessMethod `json:"access_methods,omitempty"`
	ControlledAccess []string       `json:"controlled_access,omitempty"`
}

type Checksum struct {
	Checksum string `json:"checksum"`
	Type     string `json:"type"`
}

type AccessMethod struct {
	Type      string     `json:"type"`
	AccessURL *AccessURL `json:"access_url,omitempty"`
}

type AccessURL struct {
	URL     string   `json:"url"`
	Headers []string `json:"headers,omitempty"`
}

// UploadRequest and UploadResponse are not standard DRS, but for this client, we define them for upload flows.
type UploadRequest struct {
	Checksum string `json:"checksum"`
	Size     int64  `json:"size"`
}

type UploadResponse struct {
	UploadURL string `json:"upload_url"`
}

type RegisterObjectsRequest struct {
	Objects []DrsObject `json:"objects"`
}

type RegisterObjectsResponse struct {
	Registered []DrsObject `json:"registered"`
}

// Client provides DRS operations. For testing, mock functions can be injected.
type Client struct {
	MockLookupFunc          func(ctx context.Context, checksum string) ([]DrsObject, error)
	MockRequestUploadFunc   func(ctx context.Context, req UploadRequest) (*UploadResponse, error)
	MockRegisterObjectsFunc func(ctx context.Context, req RegisterObjectsRequest) (*RegisterObjectsResponse, error)
}

// LookupByChecksum returns all DRS objects matching the given checksum.
// Corresponds to GET /objects/checksum/{checksum} in the OpenAPI spec.
func (c *Client) LookupByChecksum(ctx context.Context, checksum string) ([]DrsObject, error) {
	if c.MockLookupFunc != nil {
		return c.MockLookupFunc(ctx, checksum)
	}
	return nil, errors.New("not implemented")
}

// RequestUpload requests an upload URL for a new object (not standard DRS, but typical for LFS flows).
func (c *Client) RequestUpload(ctx context.Context, req UploadRequest) (*UploadResponse, error) {
	if c.MockRequestUploadFunc != nil {
		return c.MockRequestUploadFunc(ctx, req)
	}
	return nil, errors.New("not implemented")
}

// RegisterObjects registers new objects with the DRS service.
func (c *Client) RegisterObjects(ctx context.Context, req RegisterObjectsRequest) (*RegisterObjectsResponse, error) {
	if c.MockRegisterObjectsFunc != nil {
		return c.MockRegisterObjectsFunc(ctx, req)
	}
	return nil, errors.New("not implemented")
}
