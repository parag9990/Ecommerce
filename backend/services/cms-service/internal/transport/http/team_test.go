package httptransport

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/example/ecommerce-platform/backend/services/cms-service/internal/domain"
)

type teamProbe struct{ seller string }

func (p *teamProbe) ListTeam(_ context.Context, seller, status string, limit, offset int) ([]domain.TeamMember, int, error) {
	p.seller = seller
	return []domain.TeamMember{}, 0, nil
}

func TestTeamScopeComesFromActor(t *testing.T) {
	probe := &teamProbe{}
	h := Handler{authorizer: noopAuthorizer{}, team: probe}
	req := httptest.NewRequest("GET", "/api/v1/seller/team?seller_id=other", nil)
	w := httptest.NewRecorder()
	h.handleTeam(w, req)
	if w.Code != 403 || probe.seller != "" {
		t.Fatal("missing seller must not reach repository")
	}
	req.Header.Set(headerSellerID, "seller_local_demo")
	w = httptest.NewRecorder()
	h.handleTeam(w, req)
	if w.Code != 200 || probe.seller != "seller_local_demo" {
		t.Fatal("wrong team scope")
	}
}
