package drs

import (
	"context"
	"errors"
	"testing"
)

// TestClient_LookupByChecksum covers the use case for GET /objects/checksum/{checksum}.
// It validates that the client returns all DRS objects matching a given checksum, as per the OpenAPI spec.
// The returned object must have the correct fields and structure.
func TestClient_LookupByChecksum(t *testing.T) {
	client := &Client{
		MockLookupFunc: func(ctx context.Context, checksum string) ([]DrsObject, error) {
			if checksum == "abc123" {
				return []DrsObject{{
					ID:        "drs1",
					SelfURI:   "drs://drs.example.org/drs1",
					Size:      12345,
					Checksums: []Checksum{{Checksum: "abc123", Type: "sha-256"}},
				}}, nil
			}
			return nil, nil
		},
	}

	objs, err := client.LookupByChecksum(context.Background(), "abc123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(objs) != 1 {
		t.Errorf("expected 1 object, got %d", len(objs))
	}
	if objs[0].ID != "drs1" || objs[0].Checksums[0].Checksum != "abc123" {
		t.Errorf("unexpected object: %+v", objs[0])
	}
}

// TestClient_RequestUpload covers the use case for requesting an upload URL for a new object.
// While not a standard DRS endpoint, this is typical for LFS flows and is included for completeness.
// The test ensures the returned upload URL is correct for the given checksum and size.
func TestClient_RequestUpload(t *testing.T) {
	client := &Client{
		MockRequestUploadFunc: func(ctx context.Context, req UploadRequest) (*UploadResponse, error) {
			if req.Checksum == "abc123" && req.Size == 12345 {
				return &UploadResponse{UploadURL: "https://upload.example.org/abc123"}, nil
			}
			return nil, errors.New("not found")
		},
	}

	resp, err := client.RequestUpload(context.Background(), UploadRequest{Checksum: "abc123", Size: 12345})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.UploadURL != "https://upload.example.org/abc123" {
		t.Errorf("unexpected upload url: %v", resp.UploadURL)
	}
}

// TestClient_RegisterObjects covers the use case for registering new objects with the DRS service.
// It validates that the client can register a batch of objects and receive the registered objects in response.
// The registered objects must match the input and have all required fields.
func TestClient_RegisterObjects(t *testing.T) {
	client := &Client{
		MockRegisterObjectsFunc: func(ctx context.Context, req RegisterObjectsRequest) (*RegisterObjectsResponse, error) {
			return &RegisterObjectsResponse{Registered: req.Objects}, nil
		},
	}

	objs := []DrsObject{{
		ID:               "drs1",
		SelfURI:          "drs://drs.example.org/drs1",
		Size:             12345,
		Checksums:        []Checksum{{Checksum: "abc123", Type: "sha-256"}},
		ControlledAccess: []string{"https://example.org/consent-group-1", "https://example.org/consent-group-2"},
	}}
	resp, err := client.RegisterObjects(context.Background(), RegisterObjectsRequest{Objects: objs})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Registered) != 1 || resp.Registered[0].ID != "drs1" {
		t.Errorf("unexpected registered objects: %+v", resp.Registered)
	}
}
