package api_keys_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendatahub-io/models-as-a-service/maas-api/internal/api_keys"
	"github.com/opendatahub-io/models-as-a-service/maas-api/internal/config"
	"github.com/opendatahub-io/models-as-a-service/maas-api/internal/logger"
)

func TestImportedLiteLLMKeys(t *testing.T) {
	const litellmKey = "sk-Xy12_ab-CdEfGhIjKlMnOp"
	// sha256 of the whole key, as LiteLLM stores it.
	hash := api_keys.HashImportedAPIKey(litellmKey)
	require.Len(t, hash, 64)

	ctx := context.Background()
	for _, tt := range []struct {
		name   string
		accept bool
		key    string
		valid  bool
		reason string
	}{
		{"accepted when on", true, litellmKey, true, ""},
		{"rejected when off", false, litellmKey, false, "invalid key format"},
		{"unknown key", true, "sk-somethingelse", false, "key not found"},
		{"malformed native key is not looked up as imported", true, "sk-oai-nounderscore", false, "invalid key format"},
		{"not a key", true, "hello", false, "invalid key format"},
		{"the stored hash is not a key", true, hash, false, "invalid key format"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			store := api_keys.NewMockStore()
			cfg := &config.Config{SubscriptionMode: config.SubscriptionModeStandalone, AcceptImportedKeys: tt.accept}
			svc := api_keys.NewServiceWithLogger(store, cfg, nil, logger.Development())
			native, err := svc.CreateAPIKey(ctx, "bob", []string{"t"}, "native", "", nil, false, "", "", nil)
			require.NoError(t, err)
			require.NoError(t, store.AddKey(ctx, "alice", "3f0c5b2e-0000-4000-8000-000000000001", hash, "imported", "", []string{"team-a"}, "", "", nil, false, nil))

			got, err := svc.ValidateAPIKey(ctx, tt.key)
			require.NoError(t, err)
			assert.Equal(t, tt.valid, got.Valid)
			assert.Equal(t, tt.reason, got.Reason)
			if tt.valid {
				assert.Equal(t, "alice", got.Username)
				assert.Equal(t, []string{"team-a"}, got.Groups)
			}
			got, err = svc.ValidateAPIKey(ctx, native.Key)
			require.NoError(t, err)
			assert.True(t, got.Valid)
		})
	}
}
