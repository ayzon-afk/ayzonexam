package api

import (
	"context"
	"strconv"
	"time"

	"ayzonexam/internal/bot"
	"ayzonexam/internal/drill"
)

// Напоминания о заданиях дня (DECISIONS 2026-11-29): утром — строкой в вопросе дня (или отдельным сообщением,
// если вопрос дня выключен), вечером в 20:00 — тем, у кого идёт серия или начат день, но не закончен.
// Не больше двух сообщений в день; выключаются в профиле, кнопкой под сообщением и снова включаются /remind.

const eveningHour = 20

// drillButtons — «Открыть задания» и «Выключить напоминания».
func drillButtons(lang string) [][]bot.Button {
	return [][]bot.Button{
		{{Text: bot.T(lang, "remind.btn"), Open: "drill"}},
		{{Text: bot.T(lang, "remind.offbtn"), Data: "dr:off"}},
	}
}

// morningLine — строка утреннего напоминания: задания готовы и серия, если она есть.
func (s *server) morningLine(ctx context.Context, userID int64, lang string) string {
	line := bot.T(lang, "remind.morning")
	if st, err := s.drill.Streak(ctx, userID, s.Now(), false); err == nil && st.Days > 0 {
		line += "\n" + bot.Format(bot.T(lang, "remind.streak"), map[string]string{"n": strconv.Itoa(st.Days)})
	}
	return line
}

// SendEvening — вечернее напоминание за сегодня, если 20:00 прошло и сегодня ещё не слали.
func (s *server) SendEvening(ctx context.Context) error {
	if s.Msg == nil {
		return nil
	}
	now := s.Now()
	if now.In(tashkent).Hour() < eveningHour {
		return nil
	}
	day := drill.Day(now)
	var done bool
	if err := s.DB.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM remind_sends WHERE day = $1 AND kind = 'evening')`, day).Scan(&done); err != nil || done {
		return err
	}
	// Воскресенье — вместо напоминания недельный отчёт (weekly.go), напоминание — строкой в нём.
	if now.In(tashkent).Weekday() == time.Sunday {
		tag, err := s.DB.Exec(ctx, `INSERT INTO remind_sends (day, kind) VALUES ($1, 'evening') ON CONFLICT DO NOTHING`, day)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		return s.sendWeekly(ctx, now, day)
	}
	// Кому: напоминания включены, сегодня не всё сделано, и вчера день засчитан (идёт серия) или сегодня уже
	// начато. Кто давно не занимался, вечером не получает ничего.
	rows, err := s.DB.Query(ctx, `SELECT u.id, u.telegram_id, u.lang,
			(SELECT count(*) FROM drill_tasks t WHERE t.user_id = u.id AND t.day = $1 AND t.pos <= $2),
			(SELECT count(given) FROM drill_tasks t WHERE t.user_id = u.id AND t.day = $1 AND t.pos <= $2)
		FROM users u
		WHERE u.drill_remind AND u.onboarded_at IS NOT NULL AND u.blocked_at IS NULL
		  AND NOT EXISTS (SELECT 1 FROM drill_tasks t WHERE t.user_id = u.id AND t.day = $1 AND t.pos <= $2 HAVING count(*) > 0 AND count(*) = count(given))
		  AND (EXISTS (SELECT 1 FROM drill_tasks t WHERE t.user_id = u.id AND t.day = $1 AND t.pos <= $2 AND t.given IS NOT NULL)
		    OR EXISTS (SELECT 1 FROM drill_tasks t WHERE t.user_id = u.id AND t.day = $1::date - 1 AND t.pos <= $2 HAVING count(*) > 0 AND count(*) = count(given)))
		ORDER BY u.id`, day, drill.PerDay)
	if err != nil {
		return err
	}
	type to struct {
		id, tg      int64
		lang        string
		total, done int
	}
	var list []to
	for rows.Next() {
		var r to
		if err := rows.Scan(&r.id, &r.tg, &r.lang, &r.total, &r.done); err != nil {
			rows.Close()
			return err
		}
		list = append(list, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	tag, err := s.DB.Exec(ctx, `INSERT INTO remind_sends (day, kind) VALUES ($1, 'evening') ON CONFLICT DO NOTHING`, day)
	if err != nil || tag.RowsAffected() == 0 {
		return err // другой экземпляр сервера успел первым
	}
	sent := 0
	for _, r := range list {
		if ctx.Err() != nil {
			break
		}
		left := drill.PerDay
		if r.total > 0 {
			left = r.total - r.done
		}
		args := map[string]string{"left": strconv.Itoa(left)}
		key := "remind.evening0"
		if st, err := s.drill.Streak(ctx, r.id, now, false); err == nil && st.Days > 0 {
			key, args["n"] = "remind.evening", strconv.Itoa(st.Days)
		}
		if _, err := s.Msg.Send(ctx, r.tg, bot.Format(bot.T(r.lang, key), args), drillButtons(r.lang)); err == nil {
			sent++
		}
		time.Sleep(50 * time.Millisecond)
	}
	_, err = s.DB.Exec(context.WithoutCancel(ctx), `UPDATE remind_sends SET sent = $2 WHERE day = $1 AND kind = 'evening'`, day, sent)
	s.Log.Info("напоминание о заданиях разослано", "day", day.Format(time.DateOnly), "sent", sent, "of", len(list))
	return err
}

// remindCallback — «Выключить напоминания» под сообщением бота (dr:off).
func (s *Server) remindCallback(ctx context.Context, c *bot.Callback) {
	usr, err := s.botUser(ctx, &c.From)
	text := ""
	if err == nil && c.Data == "dr:off" {
		if err = s.drill.SetRemind(ctx, usr.ID, false); err == nil {
			text = bot.T(usr.Lang, "remind.off")
		}
	}
	if err != nil {
		s.Log.Error("напоминания: база", "err", err)
	}
	if err := s.Msg.AnswerCallback(ctx, c.ID, text); err != nil {
		s.Log.Warn("бот: callback без ответа", "err", err)
	}
}
