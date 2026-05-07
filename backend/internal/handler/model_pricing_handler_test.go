//go:build unit

package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestUserModelPricing_Unauthenticated401(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := &ModelPricingHandler{}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/model-prices/available", nil)

	h.ListAvailable(c)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestBuildModelPriceGroupMap_UsesUserSpecificRate(t *testing.T) {
	groups := []service.Group{
		{ID: 1, Name: "public", Platform: "anthropic", RateMultiplier: 1.2},
		{ID: 2, Name: "exclusive", Platform: "openai", RateMultiplier: 2},
	}

	got := buildModelPriceGroupMap(groups, map[int64]float64{2: 0.5})

	require.InDelta(t, 1.2, got[1].EffectiveRateMultiplier, 1e-12)
	require.InDelta(t, 0.5, got[2].EffectiveRateMultiplier, 1e-12)
}

func TestVisibleModelPriceGroups_IntersectionOnly(t *testing.T) {
	channelGroups := []service.AvailableGroupRef{
		{ID: 1, Name: "g1", Platform: "anthropic"},
		{ID: 2, Name: "g2", Platform: "openai"},
	}
	allowed := map[int64]userModelPriceGroup{
		2: {ID: 2, Name: "g2", Platform: "openai", RateMultiplier: 1, EffectiveRateMultiplier: 1},
	}

	got := visibleModelPriceGroups(channelGroups, allowed)

	require.Len(t, got, 1)
	require.Equal(t, int64(2), got[0].ID)
	require.Equal(t, "openai", got[0].Platform)
}

func TestGroupModelPriceGroupsByPlatform(t *testing.T) {
	groups := []userModelPriceGroup{
		{ID: 1, Name: "b", Platform: "openai"},
		{ID: 2, Name: "a", Platform: "openai"},
		{ID: 3, Name: "ant", Platform: "anthropic"},
		{ID: 4, Name: "empty"},
	}

	got := groupModelPriceGroupsByPlatform(groups)

	require.Len(t, got["openai"], 2)
	require.Equal(t, "a", got["openai"][0].Name)
	require.Equal(t, "b", got["openai"][1].Name)
	require.Len(t, got["anthropic"], 1)
	_, hasEmpty := got[""]
	require.False(t, hasEmpty)
}

func TestModelPriceRowKey_UsesGroupID(t *testing.T) {
	rowA := userModelPriceRow{
		Model:    "gpt-5.4",
		Platform: "openai",
		Channel:  "primary",
		Group:    userModelPriceGroup{ID: 1, Name: "vip"},
	}
	rowB := rowA
	rowB.Group = userModelPriceGroup{ID: 2, Name: "vip"}

	require.NotEqual(t, modelPriceRowKey(rowA), modelPriceRowKey(rowB))
}
