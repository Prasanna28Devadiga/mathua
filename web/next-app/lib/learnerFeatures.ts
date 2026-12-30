import { API_BASE } from './apiBase'
import { authedFetch } from './auth'

export interface PlaybookSummary {
  id: string
  slug: string
  name: string
  description?: string
  version?: string
  license?: string
  category?: string
  workspace_id?: string
  checksum: string
  created_at: string
  updated_at: string
}

export interface Playbook extends PlaybookSummary {
  instructions: string
  references: { path: string; content: string }[]
  provenance: Record<string, unknown>
}

export interface MemoryPreference {
  enabled: boolean
  updated_at?: string
}

export interface LearnerMemory {
  id: string
  kind: string
  key: string
  content: string
  sensitivity: string
  source: string
  version: number
  forgotten: boolean
  created_at: string
  updated_at: string
}

export interface MemoryOverview {
  enabled: boolean
  memories: LearnerMemory[]
  updated_at?: string
  egress_allowed?: boolean
}

export interface MemoryConsolidation {
  forgotten_ids: string[]
  memories: LearnerMemory[]
}

export interface MemoryContext {
  active: boolean
  memories: LearnerMemory[]
}

export interface LearningPageSummary {
  id: string
  workspace_id?: string
  title: string
  description?: string
  version: number
  sha256: string
  created_at: string
  updated_at: string
}

export interface LearningPage extends LearningPageSummary {
  html: string
}

export interface DataExport {
  id: string
  kind: string
  format: string
  status: string
  job_id?: string
  filename?: string
  content_type?: string
  byte_size: number
  sha256?: string
  last_error?: string
  expires_at?: string
  created_at: string
  updated_at: string
  completed_at?: string
}

async function readFeatureJSON<T>(res: Response, fallback: string): Promise<T> {
  if (!res.ok) {
    let message = fallback
    try {
      const body = (await res.json()) as { error?: string }
      if (body.error) message = body.error
    } catch {
      // Keep the fallback when the error body is not JSON.
    }
    throw new Error(message)
  }
  return (await res.json()) as T
}

export async function listPlaybooks(workspaceId?: string): Promise<PlaybookSummary[]> {
  const query = workspaceId ? `?workspace_id=${encodeURIComponent(workspaceId)}` : ''
  const res = await authedFetch(`${API_BASE}/api/playbooks${query}`)
  const data = await readFeatureJSON<{ playbooks?: PlaybookSummary[] }>(res, `Playbook list failed: ${res.status}`)
  return data.playbooks ?? []
}

export async function importPlaybook(
  file: File,
  idempotencyKey: string,
  workspaceId?: string,
): Promise<{ playbook: Playbook; created: boolean }> {
  const form = new FormData()
  form.set('file', file)
  if (workspaceId) form.set('workspace_id', workspaceId)
  const res = await authedFetch(`${API_BASE}/api/playbooks`, {
    method: 'POST',
    headers: { 'Idempotency-Key': idempotencyKey },
    body: form,
  })
  return readFeatureJSON(res, `Playbook import failed: ${res.status}`)
}

export async function getPlaybook(id: string): Promise<Playbook> {
  const res = await authedFetch(`${API_BASE}/api/playbooks/${encodeURIComponent(id)}`)
  const data = await readFeatureJSON<{ playbook: Playbook }>(res, `Playbook fetch failed: ${res.status}`)
  return data.playbook
}

export async function deletePlaybook(id: string): Promise<void> {
  const res = await authedFetch(`${API_BASE}/api/playbooks/${encodeURIComponent(id)}`, { method: 'DELETE' })
  if (!res.ok) await readFeatureJSON(res, `Playbook delete failed: ${res.status}`)
}

export async function getMemory(): Promise<MemoryOverview> {
  const res = await authedFetch(`${API_BASE}/api/memory`)
  return readFeatureJSON(res, `Memory fetch failed: ${res.status}`)
}

export async function setMemoryEnabled(enabled: boolean): Promise<MemoryPreference> {
  const res = await authedFetch(`${API_BASE}/api/memory/preferences`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ enabled }),
  })
  return readFeatureJSON<MemoryPreference>(res, `Memory preference update failed: ${res.status}`)
}

export async function createMemory(
  input: { kind: string; key?: string; content: string; sensitivity?: string },
): Promise<{ memory: LearnerMemory; created: boolean }> {
  const res = await authedFetch(`${API_BASE}/api/memory`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
  return readFeatureJSON(res, `Memory save failed: ${res.status}`)
}

export async function updateMemory(
  id: string,
  input: { content?: string; sensitivity?: string },
): Promise<LearnerMemory> {
  const res = await authedFetch(`${API_BASE}/api/memory/${encodeURIComponent(id)}`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
  const data = await readFeatureJSON<{ memory: LearnerMemory }>(res, `Memory update failed: ${res.status}`)
  return data.memory
}

export async function forgetMemory(id: string, purge = false): Promise<void> {
  const query = purge ? '?purge=1' : ''
  const res = await authedFetch(`${API_BASE}/api/memory/${encodeURIComponent(id)}${query}`, { method: 'DELETE' })
  if (!res.ok) await readFeatureJSON(res, `Memory forget failed: ${res.status}`)
}

export async function consolidateMemories(): Promise<MemoryConsolidation> {
  const res = await authedFetch(`${API_BASE}/api/memory/consolidate`, { method: 'POST' })
  return readFeatureJSON(res, `Memory consolidation failed: ${res.status}`)
}

export async function getMemoryContext(): Promise<MemoryContext> {
  const res = await authedFetch(`${API_BASE}/api/memory/context`)
  return readFeatureJSON(res, `Memory context failed: ${res.status}`)
}

export async function listPages(workspaceId?: string): Promise<LearningPageSummary[]> {
  const query = workspaceId ? `?workspace_id=${encodeURIComponent(workspaceId)}` : ''
  const res = await authedFetch(`${API_BASE}/api/pages${query}`)
  const data = await readFeatureJSON<{ pages?: LearningPageSummary[] }>(res, `Page list failed: ${res.status}`)
  return data.pages ?? []
}

export async function createPage(input: {
  title: string
  description?: string
  html: string
  workspace_id?: string
  idempotency_key?: string
}): Promise<{ page: LearningPage; created: boolean }> {
  const res = await authedFetch(`${API_BASE}/api/pages`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
  return readFeatureJSON(res, `Page create failed: ${res.status}`)
}

export async function getPage(id: string): Promise<LearningPage> {
  const res = await authedFetch(`${API_BASE}/api/pages/${encodeURIComponent(id)}`)
  const data = await readFeatureJSON<{ page: LearningPage }>(res, `Page fetch failed: ${res.status}`)
  return data.page
}

export async function updatePage(
  id: string,
  input: { title?: string; description?: string; html?: string },
): Promise<LearningPage> {
  const res = await authedFetch(`${API_BASE}/api/pages/${encodeURIComponent(id)}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
  const data = await readFeatureJSON<{ page: LearningPage }>(res, `Page update failed: ${res.status}`)
  return data.page
}

export async function deletePage(id: string): Promise<void> {
  const res = await authedFetch(`${API_BASE}/api/pages/${encodeURIComponent(id)}`, { method: 'DELETE' })
  if (!res.ok) await readFeatureJSON(res, `Page delete failed: ${res.status}`)
}

export async function fetchPageView(id: string): Promise<string> {
  const res = await authedFetch(`${API_BASE}/api/pages/${encodeURIComponent(id)}/view`)
  if (!res.ok) await readFeatureJSON(res, `Page view failed: ${res.status}`)
  return res.text()
}

export async function getRawPrivacyExport(): Promise<Record<string, unknown>> {
  const res = await authedFetch(`${API_BASE}/api/me/export`)
  return readFeatureJSON(res, `Privacy export failed: ${res.status}`)
}

export async function listExports(): Promise<DataExport[]> {
  const res = await authedFetch(`${API_BASE}/api/exports`)
  const data = await readFeatureJSON<{ exports?: DataExport[] }>(res, `Export list failed: ${res.status}`)
  return data.exports ?? []
}

export async function createExport(
  kind: string,
  format: string,
  idempotencyKey: string,
): Promise<{ export: DataExport; created: boolean }> {
  const res = await authedFetch(`${API_BASE}/api/exports`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'Idempotency-Key': idempotencyKey },
    body: JSON.stringify({ kind, format, idempotency_key: idempotencyKey }),
  })
  return readFeatureJSON(res, `Export request failed: ${res.status}`)
}

export async function getExport(id: string): Promise<DataExport> {
  const res = await authedFetch(`${API_BASE}/api/exports/${encodeURIComponent(id)}`)
  const data = await readFeatureJSON<{ export: DataExport }>(res, `Export fetch failed: ${res.status}`)
  return data.export
}

export async function deleteExport(id: string): Promise<void> {
  const res = await authedFetch(`${API_BASE}/api/exports/${encodeURIComponent(id)}`, { method: 'DELETE' })
  if (!res.ok) await readFeatureJSON(res, `Export delete failed: ${res.status}`)
}

export async function downloadExport(id: string): Promise<Blob> {
  const res = await authedFetch(`${API_BASE}/api/exports/${encodeURIComponent(id)}/download`)
  if (!res.ok) await readFeatureJSON(res, `Export download failed: ${res.status}`)
  return res.blob()
}
