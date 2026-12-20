-- Per-run counts: issues the run created and findings it held back for lack of
-- budget. NULL for runs recorded before this migration and for runs that never
-- reached grouping.
ALTER TABLE runs ADD COLUMN created INTEGER;
ALTER TABLE runs ADD COLUMN held INTEGER;
