export type SectionKind = 'ai' | 'acg' | 'follow_up'
export type SectionStatus = 'ready' | 'partial' | 'failed'
export type ContentStatus = 'complete' | 'partial' | 'failed'
export type FollowMode = 'once' | 'continuous'
export type FollowStatus = 'pending' | 'active' | 'paused' | 'completed' | 'cancelled'
export type RunStatus = 'pending' | 'completed' | 'no_update' | 'failed'

export interface User {
  id: string
  username: string
}

export interface AuthResponse {
  user: User
  csrf_token: string
  timezone: string
  expires_at: string
}

export interface EditionSummary {
  edition_date: string
  generation_id: string
  status: string
  content_status: ContentStatus
  schema_version: number
  published_at: string | null
  created_at: string
  lead_title: string
  lead_summary: string
  item_count: number
  ai_count: number
  acg_count: number
  follow_count: number
  source_count: number
  issue_number: number
}

export interface Source {
  id: string
  source_key: string
  title: string
  url: string
  normalized_url: string
  site_name: string
  published_at: string | null
  provider: string
}

export interface Item {
  id: string
  client_item_key: string
  title: string
  summary: string
  detail_markdown: string
  published_at: string | null
  event_key: string
  follow_run_id?: string
  importance: number
  sort_order: number
  sources: Source[]
}

export interface Section {
  id: string
  kind: SectionKind
  status: SectionStatus
  brief_markdown: string
  error_summary?: string
  sort_order: number
  items: Item[]
}

export interface EditionDetail extends EditionSummary {
  sections: Section[]
}

export interface EditionListResponse {
  items: EditionSummary[]
  total: number
}

export interface EditionDetailResponse {
  edition: EditionDetail
}

export interface SearchResult {
  id: string
  version_id: string
  edition_date: string
  section_kind: SectionKind
  title: string
  summary: string
  importance: number
  source_count: number
}

export interface SearchResponse {
  items: SearchResult[]
}

export interface LatestRun {
  id: string
  target_edition_date: string
  status: RunStatus
  result_item_key?: string
  result_generation_id?: string
  result_item_id?: string
  result_title?: string
  attempt_number: number
  last_error?: string
  completed_at?: string | null
}

export interface FollowUpSummary {
  id: string
  document_version_id: string
  item_id: string
  item_title: string
  edition_date: string
  selected_text: string
  prefix: string
  suffix: string
  start_offset: number
  end_offset: number
  note: string
  mode: FollowMode
  status: FollowStatus
  client_request_id: string
  retry_requested: boolean
  last_checked_at: string | null
  created_at: string
  updated_at: string
  run_count: number
  result_count: number
  latest_run?: LatestRun
}

export interface FollowRun {
  id: string
  follow_up_id: string
  mode: FollowMode
  target_edition_date: string
  status: RunStatus
  result_item_key?: string
  result_generation_id?: string
  attempt_number: number
  last_error?: string
  pull_count: number
  last_pulled_at: string | null
  created_at: string
  started_at: string | null
  completed_at: string | null
  result_item?: Item
}

export interface FollowUpDetail {
  follow_up: FollowUpSummary
  runs: FollowRun[]
}

export interface FollowUpStats {
  total: number
  continuous_active: number
  once_pending: number
  today_updates: number
  failed_once: number
}

export interface FollowUpList {
  items: FollowUpSummary[]
  stats: FollowUpStats
}

export interface CreateFollowUpPayload {
  document_version_id: string
  item_id: string
  selected_text: string
  prefix: string
  suffix: string
  start_offset: number
  end_offset: number
  note: string
  mode: FollowMode
  client_request_id: string
}

export interface CreateFollowUpResponse {
  follow_up: FollowUpSummary
  created: boolean
}

export interface FollowUpResponse {
  follow_up: FollowUpSummary
}

export type FollowUpAction = 'update_note' | 'pause' | 'resume' | 'cancel'

export interface UpdateFollowUpPayload {
  follow_up_id: string
  action: FollowUpAction
  note?: string
}

export interface AckResult {
  ok: boolean
  status: string
  duplicate: boolean
}
