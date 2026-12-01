CREATE TABLE IF NOT EXISTS problem_progress (
    slug TEXT PRIMARY KEY,
    track_id TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'unstarted',
    autonomy_level TEXT NOT NULL DEFAULT '',
    next_review_date TEXT NOT NULL DEFAULT '',
    last_solved_at TEXT NOT NULL DEFAULT '',
    reflection_note TEXT NOT NULL DEFAULT '',
    complexity_time TEXT NOT NULL DEFAULT '',
    complexity_space TEXT NOT NULL DEFAULT '',
    interview_ac INTEGER NOT NULL DEFAULT 0,
    ease_factor REAL NOT NULL DEFAULT 2.5,
    interval_days INTEGER NOT NULL DEFAULT 0,
    repetitions INTEGER NOT NULL DEFAULT 0,
    hints_used_last INTEGER NOT NULL DEFAULT 0,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_problem_progress_due
    ON problem_progress (status, next_review_date);

CREATE TABLE IF NOT EXISTS active_attempts (
    slug TEXT PRIMARY KEY,
    max_hint_level INTEGER NOT NULL DEFAULT 0,
    peeked_solution INTEGER NOT NULL DEFAULT 0,
    passed_in_attempt INTEGER NOT NULL DEFAULT 0,
    interview_mode_clean INTEGER NOT NULL DEFAULT 0,
    pre_submit_progress_json TEXT NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS code_drafts (
    slug TEXT NOT NULL,
    filename TEXT NOT NULL,
    content TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (slug, filename)
);

CREATE TABLE IF NOT EXISTS submissions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    slug TEXT NOT NULL,
    mode TEXT NOT NULL,
    passed INTEGER NOT NULL DEFAULT 0,
    passed_count INTEGER NOT NULL DEFAULT 0,
    total_count INTEGER NOT NULL DEFAULT 0,
    tle_count INTEGER NOT NULL DEFAULT 0,
    runtime_ms REAL NOT NULL DEFAULT 0,
    alloc_bytes INTEGER NOT NULL DEFAULT 0,
    hints_used INTEGER NOT NULL DEFAULT 0,
    interview_mode INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_submissions_slug_created
    ON submissions (slug, id DESC);

CREATE TABLE IF NOT EXISTS user_preferences (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    theme TEXT NOT NULL DEFAULT 'dark',
    vim_mode INTEGER NOT NULL DEFAULT 0,
    font_size INTEGER NOT NULL DEFAULT 14,
    daily_review_cap INTEGER NOT NULL DEFAULT 3,
    skip_toolkit INTEGER NOT NULL DEFAULT 0,
    updated_at TEXT NOT NULL
);
