export interface HealthResponse {
  ok: boolean;
  gopls_available: boolean;
  auth_required: boolean;
  content_source: string;
}

export interface AuthStatusResponse {
  locked: boolean;
}

export interface TrackDTO {
  id: string;
  title: string;
  description: string;
  timeout_s: number;
  srs_enabled: boolean;
  hints_enabled: boolean;
  unit_count: number;
  solved_count: number;
}

export interface RoadmapGroupDTO {
  slug: string;
  track_id: string;
  title: string;
  stage: number;
  order: number;
  depends_on: string[];
  priority: string;
  srs_enabled: boolean;
  hints_enabled: boolean;
  total_units: number;
  solved_units: number;
  interview_ac_units: number;
  recommended_next: boolean;
}

export interface VisualizerStep {
  label: string;
  description?: string;
  state: unknown;
}

export interface VisualizerSpec {
  engine: string;
  title: string;
  steps: VisualizerStep[];
}

export interface GroupDetailDTO {
  slug: string;
  track_id: string;
  title: string;
  summary: string;
  invariant: string;
  mental_model_md: string;
  go_template: string;
  stage: number;
  order: number;
  depends_on: string[];
  when_to_use: string[];
  signals: string[];
  pitfalls: string[];
  srs_enabled: boolean;
  hints_enabled: boolean;
  visualizer: VisualizerSpec | null;
}

export interface UnitSummaryDTO {
  slug: string;
  track_id: string;
  group_slug: string;
  title: string;
  frequency: string;
  difficulty: string;
  priority: string;
  status: string;
  next_review_date: string;
  order: number;
  lists: string[];
  signals: string[];
  interview_ac: boolean;
  srs_enabled: boolean;
}

export interface ExampleDTO {
  input: string;
  output: string;
  explanation: string;
}

export interface HintDTO {
  level: number;
  title: string;
  body_md: string;
}

export interface FileContentDTO {
  name: string;
  content: string;
}

export interface EditorFileDTO {
  name: string;
  content: string;
  lsp_uri: string;
  editable: boolean;
  is_reference: boolean;
}

export interface UnitDetailDTO {
  slug: string;
  track_id: string;
  group_slug: string;
  title: string;
  frequency: string;
  difficulty: string;
  priority: string;
  compare: string;
  io_style: string;
  render_hint: string;
  workspace_group: string;
  previous_unit: string;
  statement_md: string;
  time_complexity: string;
  space_complexity: string;
  sample_custom_input: string;
  order: number;
  timeout_s: number;
  lists: string[];
  signals: string[];
  constraints: string[];
  complexity_options: string[];
  touched_files: string[];
  examples: ExampleDTO[];
  race: boolean;
  no_perf: boolean;
  srs_enabled: boolean;
  hints_enabled: boolean;
  hint_count: number;
}

export interface ActiveAttemptDTO {
  max_hint_level: number;
  peeked_solution: boolean;
  passed_in_attempt: boolean;
  interview_mode_clean: boolean;
  suggested_autonomy: string;
  unlocked_hints: HintDTO[];
  solution_unlocked: boolean;
  solution_files?: FileContentDTO[];
  explanation_md?: string;
}

export interface ProgressDTO {
  slug: string;
  track_id: string;
  status: string;
  autonomy_level: string;
  next_review_date: string;
  last_solved_at: string;
  reflection_note: string;
  complexity_time: string;
  complexity_space: string;
  interview_ac: boolean;
  ease_factor: number;
  interval_days: number;
  repetitions: number;
  hints_used_last: number;
}

export interface CaseResultDTO {
  case_id: string;
  name: string;
  kind: string;
  status: "pass" | "fail" | "tle";
  input_display: string;
  expected_display: string;
  actual_display: string;
  stdout: string;
  error: string;
  render_hint: string;
  duration_ms: number;
  alloc_bytes: number;
}

export interface CompileErrorDTO {
  file: string;
  line: number;
  column: number;
  message: string;
}

export interface TraceFrameDTO {
  seq: number;
  case_id: string;
  engine: string;
  label: string;
  state: unknown;
}

export interface RunResultDTO {
  passed: boolean;
  passed_count: number;
  total_count: number;
  tle_count: number;
  runtime_ms: number;
  alloc_bytes: number;
  timed_out: boolean;
  cases: CaseResultDTO[];
  compile_errors: CompileErrorDTO[];
  trace_frames: TraceFrameDTO[];
  raw_output: string;
}

export interface SubmissionSummaryDTO {
  id: number;
  mode: string;
  passed: boolean;
  passed_count: number;
  total_count: number;
  tle_count: number;
  runtime_ms: number;
  alloc_bytes: number;
  hints_used: number;
  interview_mode: boolean;
  created_at: string;
}

export interface ProgressStatsDTO {
  total_dsa: number;
  solved_dsa: number;
  interview_ac_dsa: number;
  total_byodb: number;
  solved_byodb: number;
  due_today: number;
}

export interface PreferencesDTO {
  theme: "dark" | "light";
  vim_mode: boolean;
  font_size: number;
  daily_review_cap: number;
  skip_toolkit: boolean;
}

export interface TodayResponse {
  due_reviews: UnitSummaryDTO[];
  overflow_count: number;
  next_by_track: Record<string, UnitSummaryDTO | null>;
  stats: ProgressStatsDTO;
  skip_toolkit: boolean;
}

export interface RoadmapResponse {
  track: TrackDTO;
  groups: RoadmapGroupDTO[];
}

export interface GroupDetailResponse {
  group: GroupDetailDTO;
  units: UnitSummaryDTO[];
}

export interface UnitWorkspaceResponse {
  unit: UnitDetailDTO;
  group_visualizer: VisualizerSpec | null;
  files: EditorFileDTO[];
  missing_prerequisites: string[];
  active_attempt: ActiveAttemptDTO;
  progress: ProgressDTO;
  submissions: SubmissionSummaryDTO[];
}

export interface SubmitResponse {
  result: RunResultDTO;
  active_attempt: ActiveAttemptDTO;
  progress: ProgressDTO;
}

export interface BaselineResponse {
  backup_dir: string;
  files: EditorFileDTO[];
}
