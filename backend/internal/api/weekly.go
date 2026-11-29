package api

import (
	"context"
	"strconv"
	"strings"
	"time"

	"ayzonexam/internal/bot"
	"ayzonexam/internal/drill"
	"ayzonexam/internal/report"
)

// Недельный отчёт (DECISIONS 2026-11-29): в воскресенье в 20:00 вместо вечернего напоминания — итоги недели
// тем, кто за неделю хоть раз занимался и не выключил напоминания; несделанные задания дня — строкой в нём же.

// weeklyText — текст отчёта на языке lang.
func weeklyText(lang string, w report.Weekly) string {
	f := func(key string, args map[string]string) string { return bot.Format(bot.T(lang, key), args) }
	lines := []string{bot.T(lang, "weekly.title"), f("weekly.days", map[string]string{"n": strconv.Itoa(w.Days)})}
	if w.Tasks > 0 {
		lines = append(lines, f("weekly.tasks", map[string]string{"n": strconv.Itoa(w.Tasks), "r": strconv.Itoa(w.Right)}))
	}
	crits := func(key string, list []report.Crit) {
		if len(list) == 0 {
			return
		}
		var parts []string
		for _, c := range list {
			parts = append(parts, strings.ToUpper(c.Name)+" "+band(c.Was)+" → "+band(c.Now))
		}
		lines = append(lines, f(key, map[string]string{"list": strings.Join(parts, " · ")}))
	}
	crits("weekly.writing", w.Writing)
	crits("weekly.speaking", w.Speaking)
	if w.Topic != "" {
		lines = append(lines, f("weekly.topic", map[string]string{"topic": bot.T(lang, "topic."+w.Topic), "p": strconv.Itoa(-w.Change)}))
	}
	if w.Words > 0 {
		lines = append(lines, f("weekly.words", map[string]string{"n": strconv.Itoa(w.Words)}))
	}
	return strings.Join(lines, "\n")
}

func band(x float64) string { return strconv.FormatFloat(x, 'f', 1, 64) }

// sendWeekly — воскресная рассылка; день уже занят в remind_sends (SendEvening).
func (s *server) sendWeekly(ctx context.Context, now, day time.Time) error {
	rows, err := s.DB.Query(ctx, `SELECT u.id, u.telegram_id, u.lang,
			(SELECT count(*) FROM drill_tasks t WHERE t.user_id = u.id AND t.day = $1 AND t.pos <= $2),
			(SELECT count(given) FROM drill_tasks t WHERE t.user_id = u.id AND t.day = $1 AND t.pos <= $2)
		FROM users u WHERE u.drill_remind AND u.onboarded_at IS NOT NULL AND u.blocked_at IS NULL ORDER BY u.id`, day, drill.PerDay)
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
	reports := report.NewStore(s.DB)
	sent := 0
	for _, r := range list {
		if ctx.Err() != nil {
			break
		}
		w, err := reports.Week(ctx, r.id, now)
		if err != nil {
			s.Log.Warn("недельный отчёт не собран", "user", r.id, "err", err)
			continue
		}
		if w.Empty() {
			continue
		}
		text := weeklyText(r.lang, w)
		st, err := s.drill.Streak(ctx, r.id, now, false)
		if err == nil && st.Days > 0 {
			text += "\n" + bot.Format(bot.T(r.lang, "remind.streak"), map[string]string{"n": strconv.Itoa(st.Days)})
		}
		// Сегодня не всё сделано — напоминание здесь же, второго вечернего сообщения не будет.
		if r.total == 0 || r.done < r.total {
			left := drill.PerDay
			if r.total > 0 {
				left = r.total - r.done
			}
			text += "\n\n" + bot.Format(bot.T(r.lang, "weekly.left"), map[string]string{"left": strconv.Itoa(left)})
		}
		if _, err := s.Msg.Send(ctx, r.tg, text, drillButtons(r.lang)); err == nil {
			sent++
		}
		time.Sleep(50 * time.Millisecond)
	}
	_, err = s.DB.Exec(context.WithoutCancel(ctx), `UPDATE remind_sends SET sent = $2 WHERE day = $1 AND kind = 'evening'`, day, sent)
	s.Log.Info("недельный отчёт разослан", "day", day.Format(time.DateOnly), "sent", sent, "of", len(list))
	return err
}
