//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDescribeResolvedPricing_StandardAndFastTokenPrices(t *testing.T) {
	svc := newTestBillingService()
	resolved := &ResolvedPricing{
		Mode:   BillingModeToken,
		Source: PricingSourceFallback,
		BasePricing: &ModelPricing{
			InputPricePerToken:             1e-6,
			InputPricePerTokenPriority:     2e-6,
			OutputPricePerToken:            4e-6,
			OutputPricePerTokenPriority:    8e-6,
			CacheCreationPricePerToken:     3e-6,
			CacheReadPricePerToken:         0.5e-6,
			CacheReadPricePerTokenPriority: 1e-6,
		},
	}

	quote := svc.DescribeResolvedPricing("custom-model", resolved, 1.5)

	require.Equal(t, BillingModeToken, quote.BillingMode)
	require.True(t, quote.FastSupported)
	require.NotNil(t, quote.Standard.InputPrice)
	require.NotNil(t, quote.Fast)
	require.InDelta(t, 1.5e-6, *quote.Standard.InputPrice, 1e-12)
	require.InDelta(t, 6e-6, *quote.Standard.OutputPrice, 1e-12)
	require.InDelta(t, 4.5e-6, *quote.Standard.CacheWritePrice, 1e-12)
	require.InDelta(t, 0.75e-6, *quote.Standard.CacheReadPrice, 1e-12)
	require.InDelta(t, 3e-6, *quote.Fast.InputPrice, 1e-12)
	require.InDelta(t, 12e-6, *quote.Fast.OutputPrice, 1e-12)
	require.InDelta(t, 1.5e-6, *quote.Fast.CacheReadPrice, 1e-12)
}

func TestDescribeResolvedPricing_FastFallsBackToTierMultiplier(t *testing.T) {
	svc := newTestBillingService()
	resolved := &ResolvedPricing{
		Mode:   BillingModeToken,
		Source: PricingSourceChannel,
		BasePricing: &ModelPricing{
			InputPricePerToken:  2e-6,
			OutputPricePerToken: 5e-6,
		},
	}

	quote := svc.DescribeResolvedPricing("custom-model", resolved, 1)

	require.True(t, quote.FastSupported)
	require.NotNil(t, quote.Fast)
	require.InDelta(t, 2e-6, *quote.Standard.InputPrice, 1e-12)
	require.InDelta(t, 4e-6, *quote.Fast.InputPrice, 1e-12)
	require.InDelta(t, 10e-6, *quote.Fast.OutputPrice, 1e-12)
}

func TestDescribeResolvedPricing_IntervalsUseEffectiveRate(t *testing.T) {
	svc := newTestBillingService()
	max := 1000
	resolved := &ResolvedPricing{
		Mode:   BillingModeToken,
		Source: PricingSourceChannel,
		Intervals: []PricingInterval{
			{
				MinTokens:   0,
				MaxTokens:   &max,
				InputPrice:  pricePtr(1e-6),
				OutputPrice: pricePtr(3e-6),
			},
		},
	}

	quote := svc.DescribeResolvedPricing("custom-model", resolved, 2)

	require.Len(t, quote.Intervals, 1)
	require.InDelta(t, 2e-6, *quote.Intervals[0].Standard.InputPrice, 1e-12)
	require.InDelta(t, 6e-6, *quote.Intervals[0].Standard.OutputPrice, 1e-12)
}

func TestDescribeResolvedPricing_PerRequestHasNoFastQuote(t *testing.T) {
	svc := newTestBillingService()
	resolved := &ResolvedPricing{
		Mode:                   BillingModePerRequest,
		Source:                 PricingSourceChannel,
		DefaultPerRequestPrice: 0.02,
	}

	quote := svc.DescribeResolvedPricing("image-model", resolved, 2)

	require.Equal(t, BillingModePerRequest, quote.BillingMode)
	require.False(t, quote.FastSupported)
	require.Nil(t, quote.Fast)
	require.InDelta(t, 0.04, *quote.Standard.PerRequestPrice, 1e-12)
}
