import { apiClient } from '../client'
import type { Account } from '@/types'

export interface KiroAuthUrlResponse {
  auth_url: string
  session_id: string
  state: string
}

export interface KiroIDCAuthUrlResponse extends KiroAuthUrlResponse {
  client_id?: string
  region?: string
  start_url?: string
}

export interface KiroTokenInfo {
  access_token?: string
  refresh_token?: string
  profile_arn?: string
  expires_at?: string
  auth_method?: string
  provider?: string
  client_id?: string
  client_secret?: string
  client_id_hash?: string
  email?: string
  start_url?: string
  region?: string
  token_endpoint?: string
  issuer_url?: string
  scopes?: string
  auth_url?: string
  session_id?: string
  state?: string
  [key: string]: unknown
}

export interface KiroImportedAccountItem {
  name: string
  email?: string
  user_id?: string
  machine_id?: string
  status?: string
  enabled: boolean
  proxy_url?: string
  supports_refresh_token: boolean
  token_info?: KiroTokenInfo
  credentials: Record<string, unknown>
  extra?: Record<string, unknown>
  model_mapping?: Record<string, string>
}

export interface KiroParseImportResponse {
  total: number
  accounts: KiroImportedAccountItem[]
}

export interface KiroBatchImportAccountsRequest {
  token_json: string
  device_registration_json?: string
  name_prefix?: string
  group_ids?: number[]
  proxy_id?: number | null
  concurrency?: number
  priority?: number
  rate_multiplier?: number | null
  mixed_scheduling?: boolean
  sync_models?: boolean
  confirm_mixed_channel_risk?: boolean
  package_cost_rmb?: number
  package_credits?: number
  risk_loss_rate?: number
}

export interface KiroBatchImportItemResult {
  index: number
  name: string
  success: boolean
  account?: Account
  synced_models?: number
  warning?: string
  error?: string
}

export interface KiroBatchImportAccountsResponse {
  total: number
  created: number
  failed: number
  results: KiroBatchImportItemResult[]
}

export async function generateAuthUrl(payload: {
  proxy_id?: number
  provider?: string
}): Promise<KiroAuthUrlResponse> {
  const { data } = await apiClient.post<KiroAuthUrlResponse>('/admin/kiro/oauth/auth-url', payload)
  return data
}

export async function generateIDCAuthUrl(payload: {
  proxy_id?: number
  start_url?: string
  region?: string
}): Promise<KiroIDCAuthUrlResponse> {
  const { data } = await apiClient.post<KiroIDCAuthUrlResponse>('/admin/kiro/oauth/idc-auth-url', payload)
  return data
}

export async function exchangeCode(payload: {
  session_id: string
  state: string
  code: string
  callback_path?: string
  login_option?: string
  proxy_id?: number
}): Promise<KiroTokenInfo> {
  const { data } = await apiClient.post<KiroTokenInfo>('/admin/kiro/oauth/exchange-code', payload)
  return data
}

export async function refreshToken(payload: {
  refresh_token: string
  auth_method?: string
  provider?: string
  client_id?: string
  client_secret?: string
  start_url?: string
  region?: string
  profile_arn?: string
  token_endpoint?: string
  issuer_url?: string
  scopes?: string
  proxy_id?: number
}): Promise<KiroTokenInfo> {
  const { data } = await apiClient.post<KiroTokenInfo>('/admin/kiro/oauth/refresh-token', payload)
  return data
}

export async function importToken(payload: {
  token_json: string
  device_registration_json?: string
}): Promise<KiroTokenInfo> {
  const { data } = await apiClient.post<KiroTokenInfo>('/admin/kiro/oauth/import-token', payload)
  return data
}

export async function parseImport(payload: {
  token_json: string
  device_registration_json?: string
}): Promise<KiroParseImportResponse> {
  const { data } = await apiClient.post<KiroParseImportResponse>('/admin/kiro/parse-import', payload)
  return data
}

export async function importAccounts(
  payload: KiroBatchImportAccountsRequest
): Promise<KiroBatchImportAccountsResponse> {
  const { data } = await apiClient.post<KiroBatchImportAccountsResponse>(
    '/admin/kiro/import-accounts',
    payload,
    { timeout: 120000 }
  )
  return data
}

export default {
  generateAuthUrl,
  generateIDCAuthUrl,
  exchangeCode,
  refreshToken,
  importToken,
  parseImport,
  importAccounts
}
