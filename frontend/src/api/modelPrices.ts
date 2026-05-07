import { apiClient } from './client'
import type { BillingMode } from '@/constants/channel'

export interface PriceQuote {
  input_price?: number | null
  output_price?: number | null
  cache_write_price?: number | null
  cache_write_5m_price?: number | null
  cache_write_1h_price?: number | null
  cache_read_price?: number | null
  image_output_price?: number | null
  per_request_price?: number | null
}

export interface ModelPriceInterval {
  min_tokens: number
  max_tokens: number | null
  tier_label?: string
  standard: PriceQuote
  fast?: PriceQuote | null
}

export interface ModelPriceGroup {
  id: number
  name: string
  platform: string
  subscription_type: string
  rate_multiplier: number
  effective_rate_multiplier: number
  is_exclusive: boolean
}

export interface ModelPriceItem {
  model: string
  billing_model?: string
  platform: string
  channel: string
  group: ModelPriceGroup
  billing_mode: BillingMode
  source: string
  standard: PriceQuote
  fast?: PriceQuote | null
  fast_supported: boolean
  supports_cache_breakdown: boolean
  intervals?: ModelPriceInterval[]
}

export interface ModelPricesResponse {
  items: ModelPriceItem[]
}

export async function getAvailable(options?: { signal?: AbortSignal }): Promise<ModelPricesResponse> {
  const { data } = await apiClient.get<ModelPricesResponse>('/model-prices/available', {
    signal: options?.signal,
  })
  return data
}

export const modelPricesAPI = { getAvailable }

export default modelPricesAPI
