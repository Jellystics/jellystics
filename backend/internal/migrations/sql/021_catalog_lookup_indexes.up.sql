-- 021: the artist, album and series pages look catalog rows up by these keys,
-- which had no index (a sequential scan per album on the artist page).
CREATE INDEX IF NOT EXISTS idx_music_tracks_album ON jf_music_tracks ("AlbumId");
CREATE INDEX IF NOT EXISTS idx_music_tracks_artist ON jf_music_tracks ("ArtistId");
CREATE INDEX IF NOT EXISTS idx_library_episodes_series ON jf_library_episodes ("SeriesId");
