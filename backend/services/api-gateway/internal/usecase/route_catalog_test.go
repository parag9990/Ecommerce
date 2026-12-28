package usecase_test

import (
	"context"
	"os"
	"testing"

	"ecommerce/api-gateway/internal/domain"
	"ecommerce/api-gateway/internal/repository"
	"ecommerce/api-gateway/internal/usecase"
	"ecommerce/api-gateway/internal/validation"
)

func TestRouteCatalogLoadsMasterAPIContract(t *testing.T) {
	repo := repository.NewJSONRouteRepository(locateMasterAPI(t))
	catalog := usecase.NewRouteCatalogService(repo, "/api/v1")

	routes, err := catalog.ListRoutes(context.Background())
	if err != nil {
		t.Fatalf("list routes: %v", err)
	}
	if got, want := len(routes), 101; got != want {
		t.Fatalf("expected %d routes from master-api.json, got %d", want, got)
	}

	assertRoute(t, catalog, "cms.seller_team", domain.MethodGet, "/api/v1/seller/team", "cms-service", "CMSService.ListSellerTeam", domain.AuthSeller)
	assertRoute(t, catalog, "cms.seller_audit_logs", domain.MethodGet, "/api/v1/seller/audit-logs", "cms-service", "CMSService.ListAuditLogs", domain.AuthSeller)
	assertRoute(t, catalog, "auth.login", domain.MethodPost, "/api/v1/auth/login", "auth-service", "AuthService.Login", domain.AuthPublic)
	assertRoute(t, catalog, "product.detail", domain.MethodGet, "/api/v1/products/{product_id}", "product-service", "ProductService.GetProduct", domain.AuthPublic)
	assertRoute(t, catalog, "seller.product_list", domain.MethodGet, "/api/v1/seller/products", "product-service", "ProductService.ListSellerProducts", domain.AuthSeller)
	assertRoute(t, catalog, "seller.product_detail", domain.MethodGet, "/api/v1/seller/products/{product_id}", "product-service", "ProductService.GetSellerProduct", domain.AuthSeller)
	assertRoute(t, catalog, "payment.webhook", domain.MethodPost, "/api/v1/webhooks/payments/{provider}", "payment-service", "PaymentService.HandleWebhook", domain.AuthWebhook)
	assertRoute(t, catalog, "admin.setting_update", domain.MethodPatch, "/api/v1/admin/settings/{key}", "superadmin-service", "SuperadminService.UpdatePlatformSetting", domain.AuthSuperadmin)
	assertRoute(t, catalog, "admin.search_synonyms", domain.MethodGet, "/api/v1/admin/search/synonyms", "search-service", "SearchService.ListSynonyms", domain.AuthAdmin)
	assertRoute(t, catalog, "admin.search_synonym_update", domain.MethodPatch, "/api/v1/admin/search/synonyms/{synonym_id}", "search-service", "SearchService.UpdateSynonym", domain.AuthAdmin)
	assertRoute(t, catalog, "admin.audit_logs_export", domain.MethodPost, "/api/v1/admin/audit-logs/export", "superadmin-service", "SuperadminService.ExportAuditLogs", domain.AuthSuperadmin)
	assertRoute(t, catalog, "admin.payment_reconciliations", domain.MethodGet, "/api/v1/admin/payment-reconciliations", "superadmin-service", "SuperadminService.ListPaymentReconciliations", domain.AuthAdmin)
	assertRoute(t, catalog, "analytics.live", domain.MethodGet, "/api/v1/analytics/live", "session-service", "SessionService.GetLiveMetrics", domain.AuthAdmin)
	assertRoute(t, catalog, "analytics.sessions", domain.MethodGet, "/api/v1/analytics/sessions", "session-service", "SessionService.ListSessions", domain.AuthAdmin)
	assertRoute(t, catalog, "analytics.journey", domain.MethodGet, "/api/v1/analytics/sessions/{session_id}/journey", "session-service", "SessionService.GetJourney", domain.AuthAdmin)
	assertRoute(t, catalog, "analytics.funnels", domain.MethodGet, "/api/v1/analytics/funnels", "session-service", "SessionService.GetFunnelReport", domain.AuthAdmin)
	assertRoute(t, catalog, "analytics.heatmaps", domain.MethodGet, "/api/v1/analytics/heatmaps", "session-service", "SessionService.GetHeatmap", domain.AuthAdmin)
	assertRoute(t, catalog, "analytics.retention", domain.MethodGet, "/api/v1/analytics/retention", "session-service", "SessionService.GetRetentionReport", domain.AuthAdmin)
	assertRoute(t, catalog, "analytics.report_schedules_create", domain.MethodPost, "/api/v1/analytics/reports/schedules", "session-service", "SessionService.CreateReportSchedule", domain.AuthAdmin)
	assertRoute(t, catalog, "analytics.privacy_retention_update", domain.MethodPatch, "/api/v1/analytics/privacy/retention", "session-service", "SessionService.UpdateRetentionPolicy", domain.AuthSuperadmin)

	groups, err := catalog.Groups(context.Background())
	if err != nil {
		t.Fatalf("groups: %v", err)
	}
	for _, name := range []string{"auth", "products", "cart", "orders", "seller", "admin"} {
		if len(groups[name]) == 0 {
			t.Fatalf("expected group %q to be populated", name)
		}
	}

	schemas, err := catalog.Schemas(context.Background())
	if err != nil {
		t.Fatalf("schemas: %v", err)
	}
	if _, ok := schemas["CartItemInput"]; !ok {
		t.Fatal("expected CartItemInput schema to be loaded")
	}
	searchSchema, ok := schemas["SearchRequest"]
	if !ok || searchSchema.Properties["filter"].Type != "array" {
		t.Fatal("expected SearchRequest to allow repeated filter query parameters")
	}
	validator := validation.NewSchemaValidator(schemas)
	if err := validator.Validate("ManualOrderReviewRequest", map[string]any{"decision": "mark_reviewing", "reason": "QA customer dispute", "internal_note": "QA"}); err != nil {
		t.Fatal(err)
	}
	if err := validator.Validate("LoginRequest", map[string]any{"identifier": "qa@example.com", "password": "test-only", "otp": "123456", "challenge_id": "challenge_qa"}); err != nil {
		t.Fatal(err)
	}
	assertSchemaProperties(t, validator, "AuditLogListRequest", []string{"page", "page_size", "cursor", "actor_id", "action", "resource_type", "resource_id", "request_id", "from", "to"})
	assertSchemaProperties(t, validator, "SellerCampaignListRequest", []string{"page", "page_size", "status", "month"})
	assertSchemaProperties(t, validator, "LiveMetricsRequest", []string{"from", "to", "device_type", "channel", "source", "user_type"})
	assertSchemaProperties(t, validator, "SessionListRequest", []string{"page", "page_size", "status", "device_type", "channel", "country", "entry_page", "q"})
	assertSchemaProperties(t, validator, "FunnelReportRequest", []string{"from", "to", "steps", "device_type", "channel", "source", "user_type", "country", "campaign"})
	assertSchemaProperties(t, validator, "HeatmapRequest", []string{"path", "device_type", "heatmap_type", "viewport_bucket", "from", "to", "limit"})
}

func assertRoute(t *testing.T, catalog usecase.RouteCatalog, id string, method domain.HTTPMethod, path string, service string, grpcMethod string, auth domain.AuthLevel) {
	t.Helper()
	route, err := catalog.FindByID(context.Background(), id)
	if err != nil {
		t.Fatalf("find route %s: %v", id, err)
	}
	if route.Method != method || route.Path != path || route.Service != service || route.GRPCMethod != grpcMethod || route.AuthLevel != auth {
		t.Fatalf("route %s mismatch: %+v", id, route)
	}
	byKey, err := catalog.FindByKey(context.Background(), method, path)
	if err != nil {
		t.Fatalf("find route by key %s %s: %v", method, path, err)
	}
	if byKey.ID != id {
		t.Fatalf("expected route id %s by key, got %s", id, byKey.ID)
	}
}

func assertSchemaProperties(t *testing.T, validator *validation.SchemaValidator, name string, properties []string) {
	t.Helper()
	schema, ok := validator.ResolveByName(name)
	if !ok {
		t.Fatalf("expected schema %s to resolve", name)
	}
	for _, property := range properties {
		if _, ok := schema.Properties[property]; !ok {
			t.Fatalf("expected schema %s to allow property %s", name, property)
		}
	}
}

func locateMasterAPI(t *testing.T) string {
	t.Helper()
	candidates := []string{
		"api/master-api.json",
		"../api/master-api.json",
		"../../api/master-api.json",
		"../../../api/master-api.json",
		"../../../../api/master-api.json",
		"../../../../../api/master-api.json",
	}
	for _, candidate := range candidates {
		if stat, err := os.Stat(candidate); err == nil && !stat.IsDir() {
			return candidate
		}
	}
	t.Fatal("api/master-api.json not found from test working directory")
	return ""
}
