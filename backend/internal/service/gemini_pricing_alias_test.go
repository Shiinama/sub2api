package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestGeminiPricingAliases(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "resources", "model-pricing", "model_prices_and_context_window.json"))
	require.NoError(t, err)
	catalog := &PricingService{}
	catalog.pricingData, err = catalog.parsePricingData(data)
	require.NoError(t, err)
	tokens := UsageTokens{InputTokens: 1_000_000, OutputTokens: 1_000_000, CacheReadTokens: 1_000_000}
	for _, tc := range []struct {
		base                  string
		aliases               []string
		input, output, cached float64
	}{
		{"gemini-4-neon", []string{"gemini-4-neon-low", "gemini-4-neon-medium", "gemini-4-neon-high", "gemini-4-neon-xhigh"}, 3, 15, 0.15},
		{"gemini-2.5-flash", []string{"gemini-2.5-flash-thinking"}, 0.30, 2.50, 0.03},
		{"gemini-3.1-flash-lite", []string{"tab_flash_lite_preview"}, 0.25, 1.50, 0.025},
	} {
		for _, alias := range tc.aliases {
			t.Run(alias, func(t *testing.T) {
				base := catalog.GetIdentifiedModelPricing(tc.base)
				require.NotNil(t, base)
				require.Same(t, base, catalog.GetIdentifiedModelPricing(alias))
				require.Same(t, base, catalog.GetModelPricing("publishers/google/models/"+alias))
				for _, prices := range []*PricingService{catalog, nil} {
					billing := NewBillingService(&config.Config{}, prices)
					cost, err := billing.CalculateCost("models/"+alias, tokens, 0.05)
					require.NoError(t, err)
					require.InDelta(t, tc.input, cost.InputCost, 1e-12)
					require.InDelta(t, tc.output, cost.OutputCost, 1e-12)
					require.InDelta(t, tc.cached, cost.CacheReadCost, 1e-12)
					require.InDelta(t, (tc.input+tc.output+tc.cached)*0.05, cost.ActualCost, 1e-12)
				}
				override := &LiteLLMModelPricing{InputCostPerToken: 9e-6}
				custom := &PricingService{pricingData: map[string]*LiteLLMModelPricing{tc.base: base, alias: override}}
				require.Same(t, override, custom.GetModelPricing("models/"+alias))
				require.Same(t, base, custom.GetModelPricing(tc.base))
			})
		}
	}
}

func TestGeminiPricingAliasesDoNotMatchUnknownVariants(t *testing.T) {
	billing := NewBillingService(&config.Config{}, nil)
	for _, model := range []string{"gemini-4-neon-image", "gemini-4-neon-high-other", "gemini-2.5-flash-thinking-image", "tab_jump_flash_lite_preview"} {
		require.Nil(t, billing.getFallbackPricing(model), model)
		require.Equal(t, model, normalizeModelNameForPricing(model))
	}
}
