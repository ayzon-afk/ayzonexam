package api

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Серия дней и напоминания: утром — строкой в вопросе дня (или отдельно, если вопрос выключен), вечером —
// только тем, у кого серия или начатый день; выключение кнопкой, в профиле и снова /remind; заморозка — флагом.
func TestStreakAndReminders(t *testing.T) {
	// 10.12.2026, 09:30 по Ташкенту. Свой день: рассылки за день общие для всех тестов пакета.
	c := &clock{t: time.Date(2026, 12, 10, 4, 30, 0, 0, time.UTC)}
	msg := &fakeBotAPI{}
	h := newHandler(t, Deps{Now: c.now, Msg: msg})
	ctx := t.Context()
	const a, b = 9401, 9402
	for _, tg := range []int64{a, b} {
		if r := do(t, h, "PATCH", "/api/me", initDataAt(tg, c.now()), `{"goal_band":7,"onboarded":true}`); r.code != 200 {
			t.Fatalf("онбординг: %d %s", r.code, r.raw)
		}
	}
	pool.Exec(ctx, `UPDATE users SET daily_q = false WHERE telegram_id = $1`, b)
	mine := func(tg int64) []sentMsg {
		var out []sentMsg
		for _, m := range msg.sent {
			if m.chat == tg {
				out = append(out, m)
			}
		}
		return out
	}

	// Утро: у A — вопрос дня и под ним напоминание с кнопкой заданий; у B — только напоминание.
	if err := h.SendDaily(ctx); err != nil {
		t.Fatal(err)
	}
	ma, mb := mine(a), mine(b)
	if len(ma) != 1 || !strings.Contains(ma[0].text, "Вопрос дня") || !strings.Contains(ma[0].text, "5 заданий на сегодня") {
		t.Fatalf("утро A: %+v", ma)
	}
	last := ma[0].buttons[len(ma[0].buttons)-1]
	if ma[0].buttons[len(ma[0].buttons)-3][0].Open != "drill" || !strings.HasPrefix(ma[0].buttons[len(ma[0].buttons)-2][0].Data, "sd:") || last[0].Data != "dq:off" {
		t.Fatalf("кнопки утра A: %+v", ma[0].buttons)
	}
	if len(mb) != 1 || strings.Contains(mb[0].text, "Вопрос дня") || mb[0].buttons[len(mb[0].buttons)-1][0].Data != "dr:off" {
		t.Fatalf("утро B: %+v", mb)
	}

	// A делает все 5 заданий — день засчитан, серия 1.
	auth := initDataAt(a, c.now())
	r := do(t, h, "GET", "/api/drill", auth, "")
	if st := r.body["streak"].(map[string]any); st["days"] != 0.0 || st["remind"] != true {
		t.Fatalf("серия до заданий: %s", r.raw)
	}
	for i := 1; i <= 5; i++ {
		r = do(t, h, "POST", fmt.Sprintf("/api/drill/%d/answer", i), auth, `{"answer":"x"}`)
	}
	if st := r.body["streak"].(map[string]any); st["days"] != 1.0 || st["today"] != true {
		t.Fatalf("серия после 5 заданий: %s", r.raw)
	}

	// Вечер следующего дня: A (серия 1, сегодня ничего) получает «не прерывай»; B (ни серии, ни начатого дня) — нет.
	c.add(24*time.Hour + 11*time.Hour)
	if err := h.SendEvening(ctx); err != nil {
		t.Fatal(err)
	}
	ma = mine(a)
	if len(ma) != 2 || !strings.Contains(ma[1].text, "Серия 1 дн.") || !strings.Contains(ma[1].text, "осталось заданий: 5") {
		t.Fatalf("вечер A: %+v", ma)
	}
	if len(mine(b)) != 1 {
		t.Fatalf("B вечером не пишем: %+v", mine(b))
	}
	n := len(msg.sent)
	if h.SendEvening(ctx); len(msg.sent) != n {
		t.Fatal("второй раз за вечер не шлём")
	}

	// Выключить кнопкой, включить в профиле, снова выключить и включить /remind.
	h.HandleUpdate(ctx, update(t, fmt.Sprintf(`{"callback_query":{"id":"cb","data":"dr:off","from":{"id":%d,"first_name":"A"}}}`, a)))
	auth = initDataAt(a, c.now())
	if r := do(t, h, "GET", "/api/drill/streak", auth, ""); r.body["remind"] != false || r.body["days"] != 1.0 {
		t.Fatalf("после «выключить»: %s", r.raw)
	}
	if r := do(t, h, "PUT", "/api/drill/remind", auth, `{"on":true}`); r.code != 200 || r.body["remind"] != true {
		t.Fatalf("включить в профиле: %d %s", r.code, r.raw)
	}
	do(t, h, "PUT", "/api/drill/remind", auth, `{"on":false}`)
	h.HandleUpdate(ctx, update(t, fmt.Sprintf(`{"message":{"message_id":1,"from":{"id":%d,"first_name":"A"},"chat":{"id":%d,"type":"private"},"text":"/remind"}}`, a, a)))
	if r := do(t, h, "GET", "/api/drill/streak", auth, ""); r.body["remind"] != true {
		t.Fatalf("/remind: %s", r.raw)
	}

	// Пропущен 11.12. Без флага серия на 12.12 — 0; с флагом и заморозкой пропуск закрывается, серия жива.
	c.add(24 * time.Hour)
	auth = initDataAt(a, c.now())
	if r := do(t, h, "GET", "/api/drill/streak", auth, ""); r.body["days"] != 0.0 {
		t.Fatalf("пропуск без заморозки: %s", r.raw)
	}
	pool.Exec(ctx, `UPDATE users SET streak_freezes = 1 WHERE telegram_id = $1`, a)
	if r := do(t, h, "GET", "/api/drill/streak", auth, ""); r.body["days"] != 0.0 || r.body["freezes"] != 1.0 {
		t.Fatalf("заморозка выключена флагом, но сработала: %s", r.raw)
	}
	hf := newHandler(t, Deps{Now: c.now, Msg: msg, StreakFreeze: true})
	// Вчера (11.12) пропуск, позавчера (10.12) серия шла.
	r = do(t, hf, "GET", "/api/drill/streak", auth, "")
	if r.body["days"] != 1.0 || r.body["used_freeze"] != true || r.body["freezes"] != 0.0 {
		t.Fatalf("заморозка: %s", r.raw)
	}
}
