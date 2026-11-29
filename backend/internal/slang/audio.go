package slang

import (
	"context"
	"errors"
	"sync"

	"github.com/jackc/pgx/v5"
)

// Произношение: Gemini озвучивает фразу один раз — при первом нажатии «Послушать», запись хранится в media и
// дальше отдаётся всем (AI-вызов на фразу — один на всё время).

// Speaker — озвучка фразы американским голосом (ai.Checker.SpeakPhrase).
type Speaker func(ctx context.Context, text string) ([]byte, error)

var speakMu sync.Mutex // одна озвучка за раз: два нажатия на одну фразу не стоят двух запросов к AI

// Audio — id файла с произношением фразы; нет — озвучивает и сохраняет.
func (s *Store) Audio(ctx context.Context, id int64, speak Speaker) (int64, error) {
	audio, err := s.audioID(ctx, id)
	if err != nil || audio != nil {
		return deref(audio), err
	}
	speakMu.Lock()
	defer speakMu.Unlock()
	if audio, err = s.audioID(ctx, id); err != nil || audio != nil {
		return deref(audio), err
	}
	var phrase string
	if err := s.pool.QueryRow(ctx, `SELECT phrase FROM slang WHERE id = $1`, id).Scan(&phrase); err != nil {
		return 0, err
	}
	wav, err := speak(ctx, phrase)
	if err != nil {
		return 0, err
	}
	var mid int64
	err = s.pool.QueryRow(ctx, `WITH m AS (INSERT INTO media (mime, data, private) VALUES ('audio/wav', $2, false) RETURNING id)
		UPDATE slang SET audio_id = (SELECT id FROM m) WHERE id = $1 RETURNING audio_id`, id, wav).Scan(&mid)
	return mid, err
}

func (s *Store) audioID(ctx context.Context, id int64) (*int64, error) {
	var audio *int64
	err := s.pool.QueryRow(ctx, `SELECT audio_id FROM slang WHERE id = $1 AND active`, id).Scan(&audio)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return audio, err
}

func deref(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}
