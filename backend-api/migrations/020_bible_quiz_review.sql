ALTER TABLE bible_quizzes ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'approved';
ALTER TABLE bible_quizzes ADD COLUMN IF NOT EXISTS source TEXT NOT NULL DEFAULT 'curated';
ALTER TABLE bible_quizzes ADD COLUMN IF NOT EXISTS source_verse INTEGER;
CREATE INDEX IF NOT EXISTS idx_bible_quizzes_status ON bible_quizzes(status);
