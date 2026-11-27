-- Object key of a video's poster frame ('' for photos and old videos).
ALTER TABLE media ADD COLUMN IF NOT EXISTS poster_path TEXT NOT NULL DEFAULT '';
