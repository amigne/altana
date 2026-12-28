-- The parts of a file that were sent, as a JSON list of [first byte, byte after the last one].
ALTER TABLE files ADD COLUMN sent TEXT NOT NULL DEFAULT '[]';
