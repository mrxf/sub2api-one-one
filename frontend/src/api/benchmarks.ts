import { apiClient } from './client'

export interface PublicBenchmarkBrief {
  id: number
  task_id: number
  status: 'success' | 'failed' | string
  artifact_kind: 'html' | 'svg' | 'text' | string
  artifact_bytes: number
  actual_model: string
  input_tokens: number
  output_tokens: number
  reasoning_tokens: number
  error_message?: string
  latency_ms: number
  created_at: string
}

export interface PublicBenchmarkResult extends PublicBenchmarkBrief {
  rendered_html: string
  response_text?: string
  started_at: string
  finished_at: string
}

export interface PublicBenchmarkTask {
  id: number
  name: string
  account_alias: string
  account_platform?: string
  model_id: string
  reasoning_effort: string
  prompt: string
  output_type: 'auto' | 'html' | 'svg' | string
  cron_expression: string
  sort_order: number
  last_run_at: string | null
  next_run_at: string | null
  latest_result?: PublicBenchmarkResult | null
  recent_history?: PublicBenchmarkBrief[]
}

export async function getPublicBenchmarkGallery(): Promise<PublicBenchmarkTask[]> {
  const { data } = await apiClient.get<{ items: PublicBenchmarkTask[] }>('/public/benchmarks/gallery')
  return data?.items ?? []
}

export async function getPublicBenchmarkTaskResults(
  taskId: number,
  limit = 30
): Promise<PublicBenchmarkBrief[]> {
  const { data } = await apiClient.get<{ items: PublicBenchmarkBrief[] }>(
    `/public/benchmarks/tasks/${taskId}/results`,
    { params: { limit } }
  )
  return data?.items ?? []
}

export async function getPublicBenchmarkResult(resultId: number): Promise<PublicBenchmarkResult> {
  const { data } = await apiClient.get<PublicBenchmarkResult>(`/public/benchmarks/results/${resultId}`)
  return data
}
