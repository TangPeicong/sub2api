import { describe, expect, it, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import ModelPricesView from '../ModelPricesView.vue'

const { getAvailable, showError } = vi.hoisted(() => ({
  getAvailable: vi.fn(),
  showError: vi.fn(),
}))

const messages: Record<string, string> = {
  'common.refresh': 'Refresh',
  'common.error': 'Error',
  'modelPrices.searchPlaceholder': 'Search models',
  'modelPrices.billingModel': 'Billing model: {model}',
  'modelPrices.filters.allPlatforms': 'All platforms',
  'modelPrices.filters.allGroups': 'All groups',
  'modelPrices.filters.allBillingModes': 'All billing modes',
  'modelPrices.filters.allCapabilities': 'All capabilities',
  'modelPrices.filters.fastOnly': 'Fast only',
  'modelPrices.filters.cacheOnly': 'Cache only',
  'modelPrices.sort.model': 'Sort by model',
  'modelPrices.sort.standardInputAsc': 'Standard input low to high',
  'modelPrices.sort.standardInputDesc': 'Standard input high to low',
  'modelPrices.sort.fastInputAsc': 'Fast input low to high',
  'modelPrices.sort.fastInputDesc': 'Fast input high to low',
  'modelPrices.summary.models': '{count} models',
  'modelPrices.summary.rows': '{count} rows',
  'modelPrices.summary.fast': '{count} fast rows',
  'modelPrices.columns.model': 'Model / Channel',
  'modelPrices.columns.platform': 'Platform',
  'modelPrices.columns.group': 'Group',
  'modelPrices.columns.mode': 'Billing Mode',
  'modelPrices.columns.standard': 'Standard',
  'modelPrices.columns.fast': 'Fast',
  'modelPrices.columns.extra': 'Extra',
  'modelPrices.billingModes.token': 'Per Token',
  'modelPrices.billingModes.perRequest': 'Per Request',
  'modelPrices.billingModes.image': 'Per Image',
  'modelPrices.priceLabels.input': 'Input',
  'modelPrices.priceLabels.output': 'Output',
  'modelPrices.priceLabels.cacheWrite': 'Cache Write',
  'modelPrices.priceLabels.cacheWrite5m': 'Cache Write 5m',
  'modelPrices.priceLabels.cacheWrite1h': 'Cache Write 1h',
  'modelPrices.priceLabels.cacheRead': 'Cache Read',
  'modelPrices.priceLabels.imageOutput': 'Image Output',
  'modelPrices.priceLabels.perRequest': 'Per Request',
  'modelPrices.units.perMillion': '/ 1M tokens',
  'modelPrices.units.perRequest': '/ request',
  'modelPrices.sources.channel': 'Channel',
  'modelPrices.sources.litellm': 'LiteLLM',
  'modelPrices.sources.fallback': 'Fallback',
  'modelPrices.badges.cache': 'Has cache price',
  'modelPrices.badges.cacheBreakdown': '5m / 1h cache',
  'modelPrices.badges.intervals': '{count} tiers',
  'modelPrices.intervals.title': 'Tier Prices',
  'modelPrices.intervals.upTo': '0 - {max} tokens',
  'modelPrices.intervals.from': '{min}+ tokens',
  'modelPrices.intervals.range': '{min} - {max} tokens',
  'modelPrices.intervals.standard': 'Standard {price}',
  'modelPrices.intervals.fast': 'Fast {price}',
  'modelPrices.empty.title': 'No model prices',
  'modelPrices.empty.description': 'No data available',
  'modelPrices.noFast': 'Fast not supported',
  'modelPrices.noPrice': 'No price',
}

vi.mock('@/api/modelPrices', () => ({
  default: { getAvailable },
  modelPricesAPI: { getAvailable },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showError }),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) => {
        const value = messages[key] ?? key
        if (!params) return value
        return Object.entries(params).reduce(
          (text, [param, paramValue]) => text.replace(`{${param}}`, String(paramValue)),
          value,
        )
      },
    }),
  }
})

const AppLayoutStub = { template: '<div><slot /></div>' }
const TablePageLayoutStub = {
  template: '<div><slot name="filters" /><slot name="table" /></div>',
}

const rows = [
  {
    model: 'gpt-5.4',
    platform: 'openai',
    channel: 'OpenAI pool',
    group: {
      id: 1,
      name: 'vip',
      platform: 'openai',
      subscription_type: 'standard',
      rate_multiplier: 1,
      effective_rate_multiplier: 1,
      is_exclusive: false,
    },
    billing_mode: 'token',
    source: 'channel',
    standard: { input_price: 2.5e-6, output_price: 15e-6, cache_read_price: 0.25e-6 },
    fast: { input_price: 5e-6, output_price: 30e-6, cache_read_price: 0.5e-6 },
    fast_supported: true,
    supports_cache_breakdown: false,
    intervals: [
      {
        min_tokens: 0,
        max_tokens: 128000,
        standard: { input_price: 2.5e-6, output_price: 15e-6 },
        fast: { input_price: 5e-6, output_price: 30e-6 },
      },
    ],
  },
  {
    model: 'claude-sonnet-4',
    platform: 'anthropic',
    channel: 'Claude pool',
    group: {
      id: 2,
      name: 'basic',
      platform: 'anthropic',
      subscription_type: 'standard',
      rate_multiplier: 2,
      effective_rate_multiplier: 2,
      is_exclusive: false,
    },
    billing_mode: 'token',
    source: 'fallback',
    standard: { input_price: 6e-6, output_price: 30e-6 },
    fast: null,
    fast_supported: false,
    supports_cache_breakdown: false,
    intervals: [],
  },
]

function mountView() {
  return mount(ModelPricesView, {
    global: {
      stubs: {
        AppLayout: AppLayoutStub,
        TablePageLayout: TablePageLayoutStub,
        Icon: { props: ['name'], template: '<span :data-icon="name" />' },
        PlatformIcon: true,
        GroupBadge: { props: ['name'], template: '<span class="group-badge">{{ name }}</span>' },
      },
    },
  })
}

describe('ModelPricesView', () => {
  beforeEach(() => {
    getAvailable.mockReset()
    showError.mockReset()
  })

  it('renders loading then empty state', async () => {
    getAvailable.mockResolvedValue({ items: [] })
    const wrapper = mountView()

    expect(wrapper.html()).toContain('data-icon="refresh"')
    await flushPromises()

    expect(wrapper.text()).toContain('No model prices')
    expect(wrapper.text()).toContain('No data available')
  })

  it('formats prices and renders standard / fast columns', async () => {
    getAvailable.mockResolvedValue({ items: rows })

    const wrapper = mountView()
    await flushPromises()

    const text = wrapper.text()
    expect(text).toContain('gpt-5.4')
    expect(text).toContain('$2.5000 / 1M tokens')
    expect(text).toContain('$5.0000 / 1M tokens')
    expect(text).toContain('Fast not supported')
    expect(text).toContain('Has cache price')
    expect(text).toContain('Tier Prices')
    expect(text).toContain('0 - 128000 tokens')
    expect(text).toContain('Standard $2.5000 / 1M tokens')
  })

  it('filters by search and capability', async () => {
    getAvailable.mockResolvedValue({ items: rows })

    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('input[type="text"]').setValue('gpt')
    expect(wrapper.text()).toContain('gpt-5.4')
    expect(wrapper.text()).not.toContain('claude-sonnet-4')

    const selects = wrapper.findAll('select')
    await selects[3].setValue('fast')
    expect(wrapper.text()).toContain('gpt-5.4')
    expect(wrapper.text()).not.toContain('claude-sonnet-4')
  })

  it('sorts by standard price', async () => {
    getAvailable.mockResolvedValue({ items: rows })

    const wrapper = mountView()
    await flushPromises()

    const selects = wrapper.findAll('select')
    await selects[4].setValue('standard_input_desc')
    const text = wrapper.text()
    expect(text.indexOf('claude-sonnet-4')).toBeLessThan(text.indexOf('gpt-5.4'))
  })
})
