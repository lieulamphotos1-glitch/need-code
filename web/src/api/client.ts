import type {
  ActiveAttemptDTO,
  AuthStatusResponse,
  BaselineResponse,
  FileContentDTO,
  GroupDetailResponse,
  HealthResponse,
  PreferencesDTO,
  ProgressDTO,
  RoadmapResponse,
  RunResultDTO,
  SubmitResponse,
  TodayResponse,
  TrackDTO,
  UnitSummaryDTO,
  UnitWorkspaceResponse,
} from "./types";

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

async function requestJSON<T>(url: string, init?: RequestInit): Promise<T> {
  const headers = new Headers(init?.headers);
  if (init?.method && init.method !== "GET" && init.method !== "HEAD") {
    headers.set("Content-Type", "application/json");
  }
  const resp = await fetch(url, {
    ...init,
    credentials: "same-origin",
    headers,
  });
  const text = await resp.text();
  let data: unknown = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = null;
    }
  }
  if (!resp.ok) {
    const msg =
      typeof data === "object" &&
      data !== null &&
      "error" in data &&
      typeof (data as { error: unknown }).error === "string"
        ? (data as { error: string }).error
        : `Lỗi máy chủ (${resp.status})`;
    throw new ApiError(resp.status, msg);
  }
  return data as T;
}

export const api = {
  health: () => requestJSON<HealthResponse>("/api/health"),

  authStatus: () => requestJSON<AuthStatusResponse>("/api/auth/status"),

  unlock: (token: string) =>
    requestJSON<{ ok: boolean }>("/api/auth/unlock", {
      method: "POST",
      body: JSON.stringify({ token }),
    }),

  tracks: () => requestJSON<{ tracks: TrackDTO[] }>("/api/tracks"),

  today: () => requestJSON<TodayResponse>("/api/today"),

  roadmap: (track: string) =>
    requestJSON<RoadmapResponse>(`/api/roadmap?track=${encodeURIComponent(track)}`),

  groupDetail: (slug: string) =>
    requestJSON<GroupDetailResponse>(`/api/groups/${encodeURIComponent(slug)}`),

  units: (params: {
    track?: string;
    group?: string;
    frequency?: string;
    list?: string;
    status?: string;
    q?: string;
  }) => {
    const sp = new URLSearchParams();
    if (params.track) sp.set("track", params.track);
    if (params.group) sp.set("group", params.group);
    if (params.frequency) sp.set("frequency", params.frequency);
    if (params.list) sp.set("list", params.list);
    if (params.status) sp.set("status", params.status);
    if (params.q) sp.set("q", params.q);
    const qs = sp.toString();
    return requestJSON<{ units: UnitSummaryDTO[] }>(`/api/units${qs ? `?${qs}` : ""}`);
  },

  unitDetail: (slug: string) =>
    requestJSON<UnitWorkspaceResponse>(`/api/units/${encodeURIComponent(slug)}`),

  unlockHint: (slug: string, level: number) =>
    requestJSON<{ active_attempt: ActiveAttemptDTO }>(
      `/api/units/${encodeURIComponent(slug)}/hints`,
      {
        method: "POST",
        body: JSON.stringify({ action: "unlock_hint", level }),
      },
    ),

  unlockSolution: (slug: string) =>
    requestJSON<{ active_attempt: ActiveAttemptDTO }>(
      `/api/units/${encodeURIComponent(slug)}/hints`,
      {
        method: "POST",
        body: JSON.stringify({ action: "unlock_solution" }),
      },
    ),

  saveDraft: (slug: string, files: FileContentDTO[]) =>
    requestJSON<{ saved_at: string }>(`/api/units/${encodeURIComponent(slug)}/draft`, {
      method: "PUT",
      body: JSON.stringify({ files }),
    }),

  applyBaseline: (slug: string) =>
    requestJSON<BaselineResponse>(`/api/units/${encodeURIComponent(slug)}/baseline`, {
      method: "POST",
      body: JSON.stringify({ confirm: true }),
    }),

  formatCode: (slug: string, filename: string, content: string) =>
    requestJSON<{ formatted: string }>(`/api/units/${encodeURIComponent(slug)}/format`, {
      method: "POST",
      body: JSON.stringify({ filename, content }),
    }),

  runTests: (
    slug: string,
    payload: { mode: "sample" | "custom"; custom_input?: string; files: FileContentDTO[] },
  ) =>
    requestJSON<RunResultDTO>(`/api/units/${encodeURIComponent(slug)}/run`, {
      method: "POST",
      body: JSON.stringify(payload),
    }),

  submitTests: (
    slug: string,
    payload: { interview_mode: boolean; files: FileContentDTO[] },
  ) =>
    requestJSON<SubmitResponse>(`/api/units/${encodeURIComponent(slug)}/submit`, {
      method: "POST",
      body: JSON.stringify(payload),
    }),

  reflect: (
    slug: string,
    payload: {
      autonomy?: string;
      complexity_time?: string;
      complexity_space?: string;
      note: string;
    },
  ) =>
    requestJSON<{ progress: ProgressDTO }>(
      `/api/units/${encodeURIComponent(slug)}/reflect`,
      {
        method: "POST",
        body: JSON.stringify(payload),
      },
    ),

  getPreferences: () => requestJSON<PreferencesDTO>("/api/preferences"),

  updatePreferences: (prefs: PreferencesDTO) =>
    requestJSON<PreferencesDTO>("/api/preferences", {
      method: "PUT",
      body: JSON.stringify(prefs),
    }),
};
