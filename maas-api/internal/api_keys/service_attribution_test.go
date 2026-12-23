package api_keys

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/opendatahub-io/models-as-a-service/maas-api/internal/logger"
)

func TestServiceAttribution(t *testing.T) {
	login := "sa:" + uuid.NewString()
	for _, tc := range []struct {
		user    string
		request CreateAPIKeyRequest
	}{
		{login, CreateAPIKeyRequest{}},
		{"sa-policy:billing", CreateAPIKeyRequest{}},
		{"person", CreateAPIKeyRequest{OperationID: uuid.NewString()}},
		{"person", CreateAPIKeyRequest{Labels: map[string]string{"enmaas.created_by": "forged"}}},
		{login, CreateAPIKeyRequest{KeyClass: "service_account", CreatedBy: uuid.NewString(), OperationID: uuid.NewString(), Ephemeral: true}},
	} {
		if tc.request.bindAttribution(tc.user) {
			t.Fatal("unexpected attribution accepted")
		}
	}
	human := CreateAPIKeyRequest{Labels: map[string]string{"team": "test"}}
	if !human.bindAttribution("person") || len(human.Labels) != 1 {
		t.Fatal("human key labels changed")
	}
}

func TestServiceOperationUnique(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	store, err := NewPostgresStoreFromURL(t.Context(), logger.Development(), url, "test-tenant")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	login := "sa:" + uuid.NewString()
	req := CreateAPIKeyRequest{KeyClass: "service_account", CreatedBy: uuid.NewString(), OperationID: uuid.NewString()}
	if !req.bindAttribution(login) || req.Labels["enmaas.created_by"] != req.CreatedBy {
		t.Fatal("missing attribution")
	}
	expiry := time.Now().Add(time.Hour)
	add := func() error {
		return store.AddKey(t.Context(), login, uuid.NewString(), uuid.NewString(), "test", "", nil, "", "test-tenant", &expiry, false, req.Labels)
	}
	if err := add(); err != nil {
		t.Fatal(err)
	}
	if err := add(); !errors.Is(err, errOperationUsed) {
		t.Fatalf("replayed operation: %v", err)
	}
}
