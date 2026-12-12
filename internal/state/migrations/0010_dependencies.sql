CREATE TABLE issue_deps(
  issue INTEGER NOT NULL,
  blocker INTEGER NOT NULL,
  kind TEXT NOT NULL,
  why TEXT NOT NULL DEFAULT '',
  state TEXT NOT NULL CHECK(state IN ('added','removed')),
  updated_at INTEGER NOT NULL,
  PRIMARY KEY(issue, blocker)
);
CREATE TABLE dep_comments(
  issue INTEGER PRIMARY KEY,
  body TEXT NOT NULL,
  posted_at INTEGER NOT NULL
);
