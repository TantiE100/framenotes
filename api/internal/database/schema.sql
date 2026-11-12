CREATE TABLE IF NOT EXISTS projects (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  client TEXT NOT NULL,
  poster_url TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS versions (
  id TEXT PRIMARY KEY,
  project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  number INTEGER NOT NULL,
  video_url TEXT NOT NULL,
  fps INTEGER NOT NULL,
  uploaded_at TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('in_review', 'changes_requested', 'approved')),
  decision_by TEXT,
  decision_at TEXT,
  UNIQUE (project_id, number)
);

CREATE TABLE IF NOT EXISTS comments (
  id TEXT PRIMARY KEY,
  version_id TEXT NOT NULL REFERENCES versions(id) ON DELETE CASCADE,
  frame INTEGER NOT NULL CHECK (frame >= 0),
  author TEXT NOT NULL,
  role TEXT NOT NULL CHECK (role IN ('client', 'editor')),
  text TEXT NOT NULL,
  created_at TEXT NOT NULL,
  resolved INTEGER NOT NULL DEFAULT 0,
  strokes TEXT NOT NULL DEFAULT '[]'
);

CREATE INDEX IF NOT EXISTS comments_version ON comments(version_id);
