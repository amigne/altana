CREATE TABLE files (
  -- Never used again, so that an old link cannot lead to another file.
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  area TEXT NOT NULL CHECK (area IN ('download', 'upload')),
  path TEXT NOT NULL,
  owner TEXT NOT NULL,
  state TEXT NOT NULL CHECK (state IN ('incomplete', 'available', 'transferred')),
  -- The next three identify the content. Times are in nanoseconds since 1970.
  inode INTEGER NOT NULL,
  size INTEGER NOT NULL,
  modified_at INTEGER NOT NULL,
  -- When the gateway last saw the content change.
  changed_at INTEGER NOT NULL,
  completed_at INTEGER NOT NULL DEFAULT 0,
  expires_at INTEGER NOT NULL DEFAULT 0,
  -- The parts of the file that were sent, as a JSON list of [first byte, byte after the last one].
  sent TEXT NOT NULL DEFAULT '[]',
  UNIQUE (area, path)
) STRICT;

-- The user of the remote browser, who owns what it downloads.
CREATE TABLE browser_user (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  name TEXT NOT NULL
) STRICT;
