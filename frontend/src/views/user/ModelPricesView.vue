<template>
  <AppLayout>
    <TablePageLayout>
      <template #filters>
        <div class="flex flex-col gap-4">
          <div class="flex flex-col justify-between gap-4 xl:flex-row xl:items-start">
            <div class="relative w-full xl:w-96">
              <Icon
                name="search"
                size="md"
                class="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400 dark:text-gray-500"
              />
              <input
                v-model="searchQuery"
                type="text"
                :placeholder="t('modelPrices.searchPlaceholder')"
                class="input pl-10"
              />
            </div>

            <div class="flex flex-wrap items-center justify-end gap-3">
              <select v-model="platformFilter" class="input w-full sm:w-40">
                <option value="">{{ t('modelPrices.filters.allPlatforms') }}</option>
                <option v-for="platform in platforms" :key="platform" :value="platform">
                  {{ platformLabel(platform) }}
                </option>
              </select>
              <select v-model="groupFilter" class="input w-full sm:w-48">
                <option value="">{{ t('modelPrices.filters.allGroups') }}</option>
                <option v-for="group in groups" :key="group.id" :value="String(group.id)">
                  {{ group.name }}
                </option>
              </select>
              <select v-model="billingModeFilter" class="input w-full sm:w-44">
                <option value="">{{ t('modelPrices.filters.allBillingModes') }}</option>
                <option value="token">{{ t('modelPrices.billingModes.token') }}</option>
                <option value="per_request">{{ t('modelPrices.billingModes.perRequest') }}</option>
                <option value="image">{{ t('modelPrices.billingModes.image') }}</option>
              </select>
              <select v-model="capabilityFilter" class="input w-full sm:w-44">
                <option value="">{{ t('modelPrices.filters.allCapabilities') }}</option>
                <option value="fast">{{ t('modelPrices.filters.fastOnly') }}</option>
                <option value="cache">{{ t('modelPrices.filters.cacheOnly') }}</option>
              </select>
              <select v-model="sortBy" class="input w-full sm:w-48">
                <option value="model">{{ t('modelPrices.sort.model') }}</option>
                <option value="standard_input_asc">{{ t('modelPrices.sort.standardInputAsc') }}</option>
                <option value="standard_input_desc">{{ t('modelPrices.sort.standardInputDesc') }}</option>
                <option value="fast_input_asc">{{ t('modelPrices.sort.fastInputAsc') }}</option>
                <option value="fast_input_desc">{{ t('modelPrices.sort.fastInputDesc') }}</option>
              </select>
              <button
                @click="loadPrices"
                :disabled="loading"
                class="btn btn-secondary"
                :title="t('common.refresh')"
              >
                <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
              </button>
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-2 text-xs text-gray-500 dark:text-gray-400">
            <span class="rounded-full bg-gray-100 px-2.5 py-1 dark:bg-dark-700">
              {{ t('modelPrices.summary.models', { count: uniqueModelCount }) }}
            </span>
            <span class="rounded-full bg-gray-100 px-2.5 py-1 dark:bg-dark-700">
              {{ t('modelPrices.summary.rows', { count: filteredRows.length }) }}
            </span>
            <span class="rounded-full bg-gray-100 px-2.5 py-1 dark:bg-dark-700">
              {{ t('modelPrices.summary.fast', { count: fastRowCount }) }}
            </span>
          </div>
        </div>
      </template>

      <template #table>
        <div v-if="loading" class="flex min-h-[280px] items-center justify-center">
          <Icon name="refresh" size="xl" class="animate-spin text-gray-400" />
        </div>

        <div v-else-if="filteredRows.length === 0" class="flex min-h-[280px] flex-col items-center justify-center px-4 text-center">
          <Icon name="inbox" size="xl" class="mb-3 h-12 w-12 text-gray-400" />
          <p class="text-sm font-medium text-gray-700 dark:text-gray-200">{{ t('modelPrices.empty.title') }}</p>
          <p class="mt-1 max-w-md text-sm text-gray-500 dark:text-gray-400">{{ t('modelPrices.empty.description') }}</p>
        </div>

        <div v-else class="table-wrapper">
          <table class="hidden min-w-[1180px] table-fixed border-collapse text-sm lg:table">
            <thead>
              <tr>
                <th class="w-[220px]">{{ t('modelPrices.columns.model') }}</th>
                <th class="w-[120px]">{{ t('modelPrices.columns.platform') }}</th>
                <th class="w-[180px]">{{ t('modelPrices.columns.group') }}</th>
                <th class="w-[120px]">{{ t('modelPrices.columns.mode') }}</th>
                <th class="w-[220px]">{{ t('modelPrices.columns.standard') }}</th>
                <th class="w-[220px]">{{ t('modelPrices.columns.fast') }}</th>
                <th class="w-[180px]">{{ t('modelPrices.columns.extra') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in filteredRows" :key="rowKey(row)" class="transition-colors hover:bg-gray-50/70 dark:hover:bg-dark-800/60">
                <td class="align-top">
                  <div class="font-medium text-gray-900 dark:text-white">{{ row.model }}</div>
                  <div class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ row.channel }}</div>
                  <div v-if="row.billing_model && row.billing_model !== row.model" class="mt-1 text-[11px] text-gray-400">
                    {{ t('modelPrices.billingModel', { model: row.billing_model }) }}
                  </div>
                </td>
                <td class="align-top">
                  <span :class="['inline-flex items-center gap-1 rounded-md border px-2 py-0.5 text-[11px] font-medium uppercase', platformBadgeClass(row.platform)]">
                    <PlatformIcon :platform="row.platform as GroupPlatform" size="xs" />
                    {{ row.platform }}
                  </span>
                </td>
                <td class="align-top">
                  <GroupBadge
                    :name="row.group.name"
                    :platform="row.group.platform as GroupPlatform"
                    :subscription-type="(row.group.subscription_type || 'standard') as SubscriptionType"
                    :rate-multiplier="row.group.rate_multiplier"
                    :user-rate-multiplier="row.group.effective_rate_multiplier"
                    always-show-rate
                  />
                </td>
                <td class="align-top">
                  <span class="rounded-full bg-gray-100 px-2.5 py-1 text-xs font-medium text-gray-700 dark:bg-dark-700 dark:text-gray-200">
                    {{ billingModeLabel(row.billing_mode) }}
                  </span>
                  <div class="mt-2 text-[11px] uppercase tracking-wide text-gray-400">
                    {{ sourceLabel(row.source) }}
                  </div>
                </td>
                <td class="align-top">
                  <PriceStack :quote="row.standard" :mode="row.billing_mode" />
                </td>
                <td class="align-top">
                  <PriceStack
                    v-if="row.fast_supported && row.fast"
                    :quote="row.fast"
                    :mode="row.billing_mode"
                    accent
                  />
                  <span v-else class="text-xs text-gray-400">{{ t('modelPrices.noFast') }}</span>
                </td>
                <td class="align-top">
                  <div class="flex flex-col gap-1 text-xs text-gray-500 dark:text-gray-400">
                    <span v-if="hasCachePricing(row)" class="inline-flex items-center gap-1">
                      <Icon name="database" size="xs" />
                      {{ t('modelPrices.badges.cache') }}
                    </span>
                    <span v-if="row.supports_cache_breakdown" class="inline-flex items-center gap-1">
                      <Icon name="clock" size="xs" />
                      {{ t('modelPrices.badges.cacheBreakdown') }}
                    </span>
                    <span v-if="row.intervals?.length" class="inline-flex items-center gap-1">
                      <Icon name="sort" size="xs" />
                      {{ t('modelPrices.badges.intervals', { count: row.intervals.length }) }}
                    </span>
                  </div>
                  <div
                    v-if="row.intervals?.length"
                    class="mt-3 space-y-1.5 rounded-lg bg-gray-50 p-2 dark:bg-dark-900/50"
                  >
                    <div class="text-[11px] font-semibold uppercase tracking-wide text-gray-400">
                      {{ t('modelPrices.intervals.title') }}
                    </div>
                    <div
                      v-for="interval in row.intervals"
                      :key="`${rowKey(row)}:${intervalLabel(interval)}`"
                      class="rounded-md bg-white px-2 py-1.5 text-[11px] text-gray-500 shadow-sm dark:bg-dark-800 dark:text-gray-400"
                    >
                      <div class="font-medium text-gray-700 dark:text-gray-200">{{ intervalLabel(interval) }}</div>
                      <div class="mt-1 flex flex-wrap gap-x-2 gap-y-1">
                        <span>{{ t('modelPrices.intervals.standard', { price: formatQuotePrimary(interval.standard, row.billing_mode) }) }}</span>
                        <span v-if="interval.fast">
                          {{ t('modelPrices.intervals.fast', { price: formatQuotePrimary(interval.fast, row.billing_mode) }) }}
                        </span>
                      </div>
                    </div>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>

          <div class="grid gap-4 lg:hidden">
            <article
              v-for="row in filteredRows"
              :key="`card-${rowKey(row)}`"
              class="rounded-2xl border border-gray-200 bg-white p-4 shadow-sm dark:border-dark-700 dark:bg-dark-800"
            >
              <div class="flex items-start justify-between gap-3">
                <div class="min-w-0">
                  <h3 class="truncate text-base font-semibold text-gray-900 dark:text-white">{{ row.model }}</h3>
                  <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ row.channel }}</p>
                  <p v-if="row.billing_model && row.billing_model !== row.model" class="mt-1 text-[11px] text-gray-400">
                    {{ t('modelPrices.billingModel', { model: row.billing_model }) }}
                  </p>
                </div>
                <span :class="['inline-flex flex-shrink-0 items-center gap-1 rounded-md border px-2 py-0.5 text-[11px] font-medium uppercase', platformBadgeClass(row.platform)]">
                  <PlatformIcon :platform="row.platform as GroupPlatform" size="xs" />
                  {{ row.platform }}
                </span>
              </div>
              <div class="mt-3 flex flex-wrap items-center gap-2">
                <GroupBadge
                  :name="row.group.name"
                  :platform="row.group.platform as GroupPlatform"
                  :subscription-type="(row.group.subscription_type || 'standard') as SubscriptionType"
                  :rate-multiplier="row.group.rate_multiplier"
                  :user-rate-multiplier="row.group.effective_rate_multiplier"
                  always-show-rate
                />
                <span class="rounded-full bg-gray-100 px-2.5 py-1 text-xs text-gray-700 dark:bg-dark-700 dark:text-gray-200">
                  {{ billingModeLabel(row.billing_mode) }}
                </span>
              </div>
              <div class="mt-4 grid gap-3 sm:grid-cols-2">
                <div class="rounded-xl bg-gray-50 p-3 dark:bg-dark-900/60">
                  <div class="mb-2 text-xs font-semibold uppercase tracking-wide text-gray-500">{{ t('modelPrices.columns.standard') }}</div>
                  <PriceStack :quote="row.standard" :mode="row.billing_mode" />
                </div>
                <div class="rounded-xl bg-emerald-50 p-3 dark:bg-emerald-950/20">
                  <div class="mb-2 text-xs font-semibold uppercase tracking-wide text-emerald-600 dark:text-emerald-300">{{ t('modelPrices.columns.fast') }}</div>
                  <PriceStack v-if="row.fast_supported && row.fast" :quote="row.fast" :mode="row.billing_mode" accent />
                  <span v-else class="text-xs text-gray-400">{{ t('modelPrices.noFast') }}</span>
                </div>
              </div>
              <div v-if="row.intervals?.length" class="mt-4 rounded-xl bg-gray-50 p-3 dark:bg-dark-900/60">
                <div class="mb-2 text-xs font-semibold uppercase tracking-wide text-gray-500">
                  {{ t('modelPrices.intervals.title') }}
                </div>
                <div class="grid gap-2">
                  <div
                    v-for="interval in row.intervals"
                    :key="`mobile-${rowKey(row)}:${intervalLabel(interval)}`"
                    class="rounded-lg bg-white p-2 text-xs text-gray-500 dark:bg-dark-800 dark:text-gray-400"
                  >
                    <div class="font-medium text-gray-700 dark:text-gray-200">{{ intervalLabel(interval) }}</div>
                    <div class="mt-1 flex flex-wrap gap-x-3 gap-y-1">
                      <span>{{ t('modelPrices.intervals.standard', { price: formatQuotePrimary(interval.standard, row.billing_mode) }) }}</span>
                      <span v-if="interval.fast">
                        {{ t('modelPrices.intervals.fast', { price: formatQuotePrimary(interval.fast, row.billing_mode) }) }}
                      </span>
                    </div>
                  </div>
                </div>
              </div>
            </article>
          </div>
        </div>
      </template>
    </TablePageLayout>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, defineComponent, h, onMounted, ref, type PropType } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import GroupBadge from '@/components/common/GroupBadge.vue'
import modelPricesAPI, { type ModelPriceInterval, type ModelPriceItem, type PriceQuote } from '@/api/modelPrices'
import type { BillingMode } from '@/constants/channel'
import { platformBadgeClass, platformLabel } from '@/utils/platformColors'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import type { GroupPlatform, SubscriptionType } from '@/types'

type SortOption = 'model' | 'standard_input_asc' | 'standard_input_desc' | 'fast_input_asc' | 'fast_input_desc'

const { t } = useI18n()
const appStore = useAppStore()

const rows = ref<ModelPriceItem[]>([])
const loading = ref(false)
const searchQuery = ref('')
const platformFilter = ref('')
const groupFilter = ref('')
const billingModeFilter = ref('')
const capabilityFilter = ref('')
const sortBy = ref<SortOption>('model')

const PriceStack = defineComponent({
  name: 'PriceStack',
  props: {
    quote: { type: Object as PropType<PriceQuote>, required: true },
    mode: { type: String as PropType<BillingMode>, required: true },
    accent: { type: Boolean, default: false },
  },
  setup(props) {
    const items = computed(() => quoteItems(props.quote, props.mode))
    return () => h(
      'div',
      { class: 'flex flex-col gap-1.5 text-xs' },
      items.value.length
        ? items.value.map((item) => h('div', { class: 'flex items-center justify-between gap-2' }, [
            h('span', { class: 'text-gray-500 dark:text-gray-400' }, item.label),
            h('span', { class: props.accent ? 'font-semibold text-emerald-600 dark:text-emerald-300' : 'font-medium text-gray-900 dark:text-white' }, item.value),
          ]))
        : h('span', { class: 'text-gray-400' }, t('modelPrices.noPrice')),
    )
  },
})

const platforms = computed(() => uniqueSorted(rows.value.map((row) => row.platform)))
const groups = computed(() => {
  const seen = new Map<number, ModelPriceItem['group']>()
  rows.value.forEach((row) => seen.set(row.group.id, row.group))
  return Array.from(seen.values()).sort((a, b) => a.name.localeCompare(b.name))
})

const filteredRows = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  const filtered = rows.value.filter((row) => {
    const matchesSearch = !q ||
      row.model.toLowerCase().includes(q) ||
      row.channel.toLowerCase().includes(q) ||
      row.group.name.toLowerCase().includes(q) ||
      row.platform.toLowerCase().includes(q)
    if (!matchesSearch) return false
    if (platformFilter.value && row.platform !== platformFilter.value) return false
    if (groupFilter.value && String(row.group.id) !== groupFilter.value) return false
    if (billingModeFilter.value && row.billing_mode !== billingModeFilter.value) return false
    if (capabilityFilter.value === 'fast' && !row.fast_supported) return false
    if (capabilityFilter.value === 'cache' && !hasCachePricing(row)) return false
    return true
  })
  return [...filtered].sort(compareRows)
})

const uniqueModelCount = computed(() => new Set(rows.value.map((row) => `${row.platform}:${row.model}`)).size)
const fastRowCount = computed(() => rows.value.filter((row) => row.fast_supported).length)

async function loadPrices() {
  loading.value = true
  try {
    const data = await modelPricesAPI.getAvailable()
    rows.value = data.items ?? []
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    loading.value = false
  }
}

function uniqueSorted(values: string[]): string[] {
  return Array.from(new Set(values.filter(Boolean))).sort((a, b) => a.localeCompare(b))
}

function rowKey(row: ModelPriceItem): string {
  return `${row.platform}:${row.channel}:${row.group.id}:${row.model}`
}

function compareRows(a: ModelPriceItem, b: ModelPriceItem): number {
  switch (sortBy.value) {
    case 'standard_input_asc':
      return compareNullablePrice(primaryPrice(a.standard), primaryPrice(b.standard), 'asc')
    case 'standard_input_desc':
      return compareNullablePrice(primaryPrice(a.standard), primaryPrice(b.standard), 'desc')
    case 'fast_input_asc':
      return compareNullablePrice(primaryPrice(a.fast), primaryPrice(b.fast), 'asc')
    case 'fast_input_desc':
      return compareNullablePrice(primaryPrice(a.fast), primaryPrice(b.fast), 'desc')
    default:
      return `${a.platform}:${a.model}:${a.group.name}`.localeCompare(`${b.platform}:${b.model}:${b.group.name}`)
  }
}

function compareNullablePrice(a: number | null, b: number | null, direction: 'asc' | 'desc'): number {
  const missing = Number.POSITIVE_INFINITY
  const av = a ?? missing
  const bv = b ?? missing
  const result = av === bv ? 0 : av > bv ? 1 : -1
  return direction === 'asc' ? result : -result
}

function primaryPrice(quote?: PriceQuote | null): number | null {
  if (!quote) return null
  return quote.input_price ?? quote.per_request_price ?? quote.output_price ?? null
}

function hasCachePricing(row: ModelPriceItem): boolean {
  return quoteHasCache(row.standard) || quoteHasCache(row.fast) || (row.intervals ?? []).some((iv) => quoteHasCache(iv.standard) || quoteHasCache(iv.fast))
}

function quoteHasCache(quote?: PriceQuote | null): boolean {
  return !!(
    quote?.cache_write_price ||
    quote?.cache_write_5m_price ||
    quote?.cache_write_1h_price ||
    quote?.cache_read_price
  )
}

function quoteItems(quote: PriceQuote, mode: BillingMode) {
  const price = (value?: number | null) => value == null ? null : formatPriceWithUnit(value, mode)
  const candidates: Array<{ label: string; value: string | null }> = [
    { label: t('modelPrices.priceLabels.input'), value: price(quote.input_price) },
    { label: t('modelPrices.priceLabels.output'), value: price(quote.output_price) },
    { label: t('modelPrices.priceLabels.cacheWrite'), value: price(quote.cache_write_price) },
    { label: t('modelPrices.priceLabels.cacheWrite5m'), value: price(quote.cache_write_5m_price) },
    { label: t('modelPrices.priceLabels.cacheWrite1h'), value: price(quote.cache_write_1h_price) },
    { label: t('modelPrices.priceLabels.cacheRead'), value: price(quote.cache_read_price) },
    { label: t('modelPrices.priceLabels.imageOutput'), value: price(quote.image_output_price) },
    { label: t('modelPrices.priceLabels.perRequest'), value: price(quote.per_request_price) },
  ]
  return candidates
    .filter((item): item is { label: string; value: string } => !!item.value)
    .map((item) => ({ label: item.label, value: item.value }))
}

function intervalLabel(interval: ModelPriceInterval): string {
  if (interval.tier_label) return interval.tier_label
  if (interval.max_tokens == null) {
    return t('modelPrices.intervals.from', { min: String(interval.min_tokens) })
  }
  if (interval.min_tokens <= 0) {
    return t('modelPrices.intervals.upTo', { max: String(interval.max_tokens) })
  }
  return t('modelPrices.intervals.range', {
    min: String(interval.min_tokens),
    max: String(interval.max_tokens),
  })
}

function formatQuotePrimary(quote: PriceQuote, mode: BillingMode): string {
  const value = primaryPrice(quote)
  return value == null ? t('modelPrices.noPrice') : formatPriceWithUnit(value, mode)
}

function formatPriceWithUnit(value: number, mode: BillingMode): string {
  const unit = mode === 'token' ? t('modelPrices.units.perMillion') : t('modelPrices.units.perRequest')
  return `${formatPrice(value, mode)} ${unit}`
}

function formatPrice(value: number, mode: BillingMode): string {
  const normalized = mode === 'token' ? value * 1_000_000 : value
  if (normalized >= 1) return `$${normalized.toFixed(4)}`
  if (normalized >= 0.01) return `$${normalized.toFixed(6)}`
  return `$${normalized.toPrecision(4)}`
}

function billingModeLabel(mode: string): string {
  if (mode === 'per_request') return t('modelPrices.billingModes.perRequest')
  if (mode === 'image') return t('modelPrices.billingModes.image')
  return t('modelPrices.billingModes.token')
}

function sourceLabel(source: string): string {
  if (source === 'channel') return t('modelPrices.sources.channel')
  if (source === 'litellm') return t('modelPrices.sources.litellm')
  return t('modelPrices.sources.fallback')
}

onMounted(loadPrices)
</script>
