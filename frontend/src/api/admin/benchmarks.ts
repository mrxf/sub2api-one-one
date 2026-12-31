import { apiClient } from '../client'

export interface BenchmarkTask {
  id: number
  name: string
  account_id: number
  account_name?: string
  account_platform?: string
  account_alias: string
  model_id: string
  reasoning_effort: string
  prompt: string
  output_type: 'auto' | 'html' | 'svg'
  cron_expression: string
  enabled: boolean
  is_public: boolean
  max_results: number
  sort_order: number
  last_run_at: string | null
  next_run_at: string | null
  created_at: string
  updated_at: string
}

export interface BenchmarkResult {
  id: number
  task_id: number
  status: 'success' | 'failed' | string
  response_text?: string
  rendered_html?: string
  artifact_kind: 'html' | 'svg' | 'text' | string
  artifact_bytes: number
  actual_model: string
  input_tokens: number
  output_tokens: number
  reasoning_tokens: number
  error_message?: string
  latency_ms: number
  started_at: string
  finished_at: string
  created_at: string
}

export interface SaveBenchmarkTaskRequest {
  name: string
  account_id: number
  account_alias: string
  model_id: string
  reasoning_effort?: string
  prompt: string
  output_type?: 'auto' | 'html' | 'svg'
  cron_expression?: string
  enabled?: boolean
  is_public?: boolean
  max_results?: number
  sort_order?: number
}

export async function listTasks(): Promise<BenchmarkTask[]> {
  const { data } = await apiClient.get<{ items: BenchmarkTask[] }>('/admin/benchmarks/tasks')
  return data?.items ?? []
}

export async function createTask(payload: SaveBenchmarkTaskRequest): Promise<BenchmarkTask> {
  const { data } = await apiClient.post<BenchmarkTask>('/admin/benchmarks/tasks', payload)
  return data
}

export async function updateTask(
  id: number,
  payload: Partial<SaveBenchmarkTaskRequest>
): Promise<BenchmarkTask> {
  const { data } = await apiClient.put<BenchmarkTask>(`/admin/benchmarks/tasks/${id}`, payload)
  return data
}

export async function deleteTask(id: number): Promise<void> {
  await apiClient.delete(`/admin/benchmarks/tasks/${id}`)
}

export async function runTaskNow(id: number): Promise<BenchmarkResult> {
  const { data } = await apiClient.post<BenchmarkResult>(`/admin/benchmarks/tasks/${id}/run`, undefined, {
    timeout: 210000
  })
  return data
}

export async function listTaskResults(
  taskId: number,
  limit = 30,
  includePayload = false
): Promise<BenchmarkResult[]> {
  const { data } = await apiClient.get<{ items: BenchmarkResult[] }>(
    `/admin/benchmarks/tasks/${taskId}/results`,
    { params: { limit, include_payload: includePayload } }
  )
  return data?.items ?? []
}

export async function deleteResult(resultId: number): Promise<void> {
  await apiClient.delete(`/admin/benchmarks/results/${resultId}`)
}

export default {
  listTasks,
  createTask,
  updateTask,
  deleteTask,
  runTaskNow,
  listTaskResults,
  deleteResult
}
