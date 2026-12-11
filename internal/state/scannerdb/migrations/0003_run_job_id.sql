-- Link a run to the controller job that executed it (NULL for runs recorded
-- before this migration and for built-in scanners, which run no job).
ALTER TABLE runs ADD COLUMN job_id TEXT;
