package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"

	"github.com/opendatahub-io/models-as-a-service/maas-api/internal/api_keys"
	"github.com/opendatahub-io/models-as-a-service/maas-api/internal/config"
	"github.com/opendatahub-io/models-as-a-service/maas-api/internal/logger"
	"github.com/opendatahub-io/models-as-a-service/maas-api/internal/metrics"
)

// Exercise the EnMaaS registration, strict identity middleware, and existing
// handler/service together; no Kubernetes clients or subscription selector.
func TestEnMaaSBulkRevokeRoute(t *testing.T) {
	tests := []struct {
		name       string
		actor      string
		groups     string
		body       string
		wantStatus int
		wantCount  int
		wantDryRun bool
		revoked    []string
	}{
		{name: "self dry run preserves all keys", actor: "alice", groups: `["users"]`,
			body: `{"username":"alice","dryRun":true}`, wantStatus: http.StatusOK, wantCount: 2, wantDryRun: true},
		{name: "self revoke is scoped to user and tenant", actor: "alice", groups: `["users"]`,
			body: `{"username":"alice"}`, wantStatus: http.StatusOK, wantCount: 2, revoked: []string{"alice-a", "alice-b"}},
		{name: "cross user denied even with admin group", actor: "alice", groups: `["system:masters","admin"]`,
			body: `{"username":"bob"}`, wantStatus: http.StatusForbidden},
		{name: "subscription scope denied to non admin", actor: "alice", groups: `["users"]`,
			body: `{"username":"alice","subscription":"sub-a"}`, wantStatus: http.StatusForbidden},
		{name: "trusted admin targeted revoke", actor: "admin", groups: `["users"]`,
			body: `{"username":"alice","subscription":"sub-a"}`, wantStatus: http.StatusOK, wantCount: 1, revoked: []string{"alice-a"}},
		{name: "trusted admin cross user revoke", actor: "admin", groups: `["users"]`,
			body: `{"username":"bob"}`, wantStatus: http.StatusOK, wantCount: 1, revoked: []string{"bob-a"}},
		{name: "missing username rejected by strict auth", groups: `["users"]`,
			body: `{"username":"alice"}`, wantStatus: http.StatusInternalServerError},
		{name: "missing groups rejected by strict auth", actor: "alice",
			body: `{"username":"alice"}`, wantStatus: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			t.Cleanup(cancel)
			store := api_keys.NewMockStore()
			keys := []struct{ id, user, subscription, tenant string }{
				{"alice-a", "alice", "sub-a", "tenant-a"},
				{"alice-b", "alice", "sub-b", "tenant-a"},
				{"bob-a", "bob", "sub-a", "tenant-a"},
				{"alice-other-tenant", "alice", "sub-a", "tenant-b"},
				{"bob-other-tenant", "bob", "sub-a", "tenant-b"},
			}
			for _, key := range keys {
				require.NoError(t, store.AddKey(ctx, key.user, key.id, "hash-"+key.id,
					key.id, "", []string{"users"}, key.subscription, key.tenant, nil, false, nil))
			}
			cfg := &config.Config{
				DeploymentProfile: config.DeploymentProfileEnMaaS,
				SubscriptionMode:  config.SubscriptionModeStandalone,
				TenantName:        "tenant-a",
				TrustedAdminUsers: []string{"admin"},
			}
			recorder, err := metrics.NewPrometheusRecorder(prometheus.NewRegistry())
			require.NoError(t, err)
			router := gin.New()
			require.NoError(t, registerEnMaaSHandlers(ctx, logger.New(false), router, cfg, store, recorder))

			req := httptest.NewRequest(http.MethodPost, "/v1/api-keys/bulk-revoke", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-MaaS-Username", tt.actor)
			req.Header.Set("X-MaaS-Group", tt.groups)
			// Tenant identity must come from deployment config, not this header.
			req.Header.Set("X-MaaS-Tenant", "tenant-b")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, req)
			require.Equal(t, tt.wantStatus, response.Code, response.Body.String())
			if tt.wantStatus == http.StatusOK {
				var result api_keys.BulkRevokeResponse
				require.NoError(t, json.Unmarshal(response.Body.Bytes(), &result))
				require.Equal(t, tt.wantCount, result.RevokedCount)
				require.Equal(t, tt.wantDryRun, result.DryRun)
			}
			for _, key := range keys {
				got, err := store.Get(ctx, key.id)
				require.NoError(t, err)
				want := api_keys.StatusActive
				for _, id := range tt.revoked {
					if id == key.id {
						want = api_keys.StatusRevoked
					}
				}
				require.Equal(t, want, got.Status, "key %s", key.id)
			}
		})
	}
}
