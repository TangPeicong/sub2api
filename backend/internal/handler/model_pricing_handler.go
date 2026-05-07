package handler

import (
	"sort"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// ModelPricingHandler 处理用户侧模型报价查询。
type ModelPricingHandler struct {
	channelService  *service.ChannelService
	apiKeyService   *service.APIKeyService
	billingService  *service.BillingService
	pricingResolver *service.ModelPricingResolver
	settingService  *service.SettingService
}

func NewModelPricingHandler(
	channelService *service.ChannelService,
	apiKeyService *service.APIKeyService,
	billingService *service.BillingService,
	pricingResolver *service.ModelPricingResolver,
	settingService *service.SettingService,
) *ModelPricingHandler {
	return &ModelPricingHandler{
		channelService:  channelService,
		apiKeyService:   apiKeyService,
		billingService:  billingService,
		pricingResolver: pricingResolver,
		settingService:  settingService,
	}
}

type userModelPriceGroup struct {
	ID                      int64   `json:"id"`
	Name                    string  `json:"name"`
	Platform                string  `json:"platform"`
	SubscriptionType        string  `json:"subscription_type"`
	RateMultiplier          float64 `json:"rate_multiplier"`
	EffectiveRateMultiplier float64 `json:"effective_rate_multiplier"`
	IsExclusive             bool    `json:"is_exclusive"`
}

type userModelPriceRow struct {
	Model                  string                         `json:"model"`
	BillingModel           string                         `json:"billing_model"`
	Platform               string                         `json:"platform"`
	Channel                string                         `json:"channel"`
	Group                  userModelPriceGroup            `json:"group"`
	BillingMode            string                         `json:"billing_mode"`
	Source                 string                         `json:"source"`
	Standard               service.PriceQuote             `json:"standard"`
	Fast                   *service.PriceQuote            `json:"fast"`
	FastSupported          bool                           `json:"fast_supported"`
	SupportsCacheBreakdown bool                           `json:"supports_cache_breakdown"`
	Intervals              []service.PricingIntervalQuote `json:"intervals,omitempty"`
}

type userModelPriceResponse struct {
	Items []userModelPriceRow `json:"items"`
}

// ListAvailable 列出当前用户可见模型的实际报价。
// GET /api/v1/model-prices/available
func (h *ModelPricingHandler) ListAvailable(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	if !h.featureEnabled(c) {
		response.Success(c, userModelPriceResponse{Items: []userModelPriceRow{}})
		return
	}

	userGroups, err := h.apiKeyService.GetAvailableGroups(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	groupRates, err := h.apiKeyService.GetUserGroupRates(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	allowedGroups := buildModelPriceGroupMap(userGroups, groupRates)

	channels, err := h.channelService.ListAvailable(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	rows := h.buildRows(c, channels, allowedGroups)
	response.Success(c, userModelPriceResponse{Items: rows})
}

func (h *ModelPricingHandler) featureEnabled(c *gin.Context) bool {
	if h.settingService == nil {
		return false
	}
	return h.settingService.GetAvailableChannelsRuntime(c.Request.Context()).Enabled
}

func buildModelPriceGroupMap(groups []service.Group, userRates map[int64]float64) map[int64]userModelPriceGroup {
	out := make(map[int64]userModelPriceGroup, len(groups))
	for i := range groups {
		g := groups[i]
		effectiveRate := g.RateMultiplier
		if userRates != nil {
			if rate, ok := userRates[g.ID]; ok {
				effectiveRate = rate
			}
		}
		out[g.ID] = userModelPriceGroup{
			ID:                      g.ID,
			Name:                    g.Name,
			Platform:                g.Platform,
			SubscriptionType:        g.SubscriptionType,
			RateMultiplier:          g.RateMultiplier,
			EffectiveRateMultiplier: effectiveRate,
			IsExclusive:             g.IsExclusive,
		}
	}
	return out
}

func (h *ModelPricingHandler) buildRows(
	c *gin.Context,
	channels []service.AvailableChannel,
	allowedGroups map[int64]userModelPriceGroup,
) []userModelPriceRow {
	rows := make([]userModelPriceRow, 0)
	seen := make(map[string]struct{})

	for _, ch := range channels {
		if ch.Status != service.StatusActive {
			continue
		}
		visibleGroups := visibleModelPriceGroups(ch.Groups, allowedGroups)
		if len(visibleGroups) == 0 {
			continue
		}
		groupsByPlatform := groupModelPriceGroupsByPlatform(visibleGroups)
		for _, model := range ch.SupportedModels {
			groups := groupsByPlatform[model.Platform]
			for _, group := range groups {
				row, ok := h.buildRow(c, ch.Name, model, group)
				if !ok {
					continue
				}
				key := modelPriceRowKey(row)
				if _, exists := seen[key]; exists {
					continue
				}
				seen[key] = struct{}{}
				rows = append(rows, row)
			}
		}
	}

	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Platform != rows[j].Platform {
			return rows[i].Platform < rows[j].Platform
		}
		if rows[i].Model != rows[j].Model {
			return strings.ToLower(rows[i].Model) < strings.ToLower(rows[j].Model)
		}
		if rows[i].Channel != rows[j].Channel {
			return strings.ToLower(rows[i].Channel) < strings.ToLower(rows[j].Channel)
		}
		return strings.ToLower(rows[i].Group.Name) < strings.ToLower(rows[j].Group.Name)
	})
	return rows
}

func (h *ModelPricingHandler) buildRow(
	c *gin.Context,
	channelName string,
	model service.SupportedModel,
	group userModelPriceGroup,
) (userModelPriceRow, bool) {
	billingModel := model.BillingModel
	if billingModel == "" {
		billingModel = model.Name
	}
	resolved := h.pricingResolver.Resolve(c.Request.Context(), service.PricingInput{
		Model:   billingModel,
		GroupID: &group.ID,
	})
	quote := h.billingService.DescribeResolvedPricing(billingModel, resolved, group.EffectiveRateMultiplier)
	if quote == nil {
		return userModelPriceRow{}, false
	}
	return userModelPriceRow{
		Model:                  model.Name,
		BillingModel:           billingModel,
		Platform:               model.Platform,
		Channel:                channelName,
		Group:                  group,
		BillingMode:            string(quote.BillingMode),
		Source:                 quote.Source,
		Standard:               quote.Standard,
		Fast:                   quote.Fast,
		FastSupported:          quote.FastSupported,
		SupportsCacheBreakdown: quote.SupportsCacheBreakdown,
		Intervals:              quote.Intervals,
	}, true
}

func visibleModelPriceGroups(
	channelGroups []service.AvailableGroupRef,
	allowedGroups map[int64]userModelPriceGroup,
) []userModelPriceGroup {
	out := make([]userModelPriceGroup, 0, len(channelGroups))
	for _, ref := range channelGroups {
		group, ok := allowedGroups[ref.ID]
		if !ok {
			continue
		}
		if group.Platform == "" {
			group.Platform = ref.Platform
		}
		out = append(out, group)
	}
	return out
}

func groupModelPriceGroupsByPlatform(groups []userModelPriceGroup) map[string][]userModelPriceGroup {
	out := make(map[string][]userModelPriceGroup, 4)
	for _, group := range groups {
		if group.Platform == "" {
			continue
		}
		out[group.Platform] = append(out[group.Platform], group)
	}
	for platform := range out {
		sort.SliceStable(out[platform], func(i, j int) bool {
			return strings.ToLower(out[platform][i].Name) < strings.ToLower(out[platform][j].Name)
		})
	}
	return out
}

func modelPriceRowKey(row userModelPriceRow) string {
	return strings.Join([]string{
		strings.ToLower(row.Platform),
		strings.ToLower(row.Model),
		strings.ToLower(row.Channel),
		strconv.FormatInt(row.Group.ID, 10),
	}, "\x00")
}
