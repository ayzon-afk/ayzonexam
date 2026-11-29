-- Дуэль на словах (DECISIONS 2026-11-29): режим words — вопросы из фраз «Как говорят американцы», которые оба
-- игрока уже учили (slang_progress); synonyms — прежняя дуэль на синонимах.
ALTER TABLE duels ADD COLUMN mode text NOT NULL DEFAULT 'synonyms' CHECK (mode IN ('synonyms', 'words'));
