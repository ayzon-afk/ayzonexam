package api

import (
	"context"
	"strconv"
	"strings"
	"time"

	"ayzonexam/internal/bot"
	"ayzonexam/internal/users"
)

// Speaking дня в боте (DECISIONS 2026-11-29): в утреннем сообщении — вопрос Part 1 (один на всех, по кругу),
// живая фраза для ответа и кнопка «Ответить голосом». Кнопка ставит бота ждать голосовое по этому вопросу —
// дальше работает тренажёр /speaking как есть: балл, 2–3 ошибки, ошибки — в тренажёр «Мои ошибки».

type speakDay struct {
	id   int64
	text string
}

// speakingOfDay — вопрос Part 1 на день day; ok = false — вопросов нет.
func (s *server) speakingOfDay(ctx context.Context, day time.Time) (speakDay, bool) {
	var q speakDay
	err := s.DB.QueryRow(ctx, `SELECT id, text FROM speaking_questions WHERE part = 1 AND active
		ORDER BY id OFFSET ($1::bigint % GREATEST((SELECT count(*) FROM speaking_questions WHERE part = 1 AND active), 1)) LIMIT 1`,
		day.Unix()/86400).Scan(&q.id, &q.text)
	return q, err == nil
}

// speakingLine — строки «Speaking дня» и «живая фраза» на языке lang и кнопка ответа; "" — вопросов нет.
func (s *server) speakingLine(ctx context.Context, lang string, day time.Time) (string, *bot.Button) {
	q, ok := s.speakingOfDay(ctx, day)
	if !ok {
		return "", nil
	}
	line := bot.Format(bot.T(lang, "speakday.line"), map[string]string{"q": q.text})
	if w, err := s.slang.SpeakingWord(ctx, lang, day); err == nil {
		line += "\n" + bot.Format(bot.T(lang, "speakday.phrase"), map[string]string{"phrase": w.Phrase, "meaning": w.Meaning})
	}
	return line, &bot.Button{Text: bot.T(lang, "speakday.btn"), Data: "sd:" + strconv.FormatInt(q.id, 10)}
}

// speakDayCallback — «Ответить голосом» (sd:<id вопроса>): бот ждёт голосовое по вопросу Part 1, как после
// /speaking. Занятого ученика (пишет в поддержку) не перебивает.
func (s *Server) speakDayCallback(ctx context.Context, c *bot.Callback) {
	if err := s.Msg.AnswerCallback(ctx, c.ID, ""); err != nil {
		s.Log.Warn("бот: callback без ответа", "err", err)
	}
	usr, err := s.botUser(ctx, &c.From)
	if err != nil || usr.BlockedAt != nil {
		return
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(c.Data, "sd:"), 10, 64)
	if err != nil {
		return
	}
	var text string
	if err := s.DB.QueryRow(ctx, `SELECT text FROM speaking_questions WHERE id = $1 AND part = 1 AND active`, id).Scan(&text); err != nil {
		return
	}
	if usr.BotState == "help" {
		return
	}
	s.startSpeakingAnswer(ctx, usr, id, text)
}

func (s *Server) startSpeakingAnswer(ctx context.Context, usr users.User, id int64, text string) {
	s.setState(ctx, usr, "speaking:"+strconv.FormatInt(id, 10))
	s.say(ctx, usr.TelegramID, usr.Lang, "speaking.ask", map[string]string{"q": text}, "-")
}
