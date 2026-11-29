package api

import (
	"fmt"
	"testing"
	"time"

	"ayzonexam/internal/drill"
)

// Тренажёр «Мои ошибки»: ошибки разбора Writing → задания дня → ответ → повтор по расписанию → итог.
func TestDrillFlow(t *testing.T) {
	h := newHandler(t, Deps{})
	ctx := t.Context()
	auth := initData(9301, "")
	if r := do(t, h, "GET", "/api/me", auth, ""); r.code != 200 {
		t.Fatalf("%d %s", r.code, r.raw)
	}
	var uid int64
	pool.QueryRow(ctx, `SELECT id FROM users WHERE telegram_id = 9301`).Scan(&uid)

	// Разбор двухдневной давности с двумя ошибками и одной ошибкой произношения; одна проверка ещё в очереди.
	fb := `{"summary":"s","criteria":{},"mistakes":[
		{"quote":"Technology are changing our lives.","fix":"Technology is changing our lives.","why":"technology — ед. число","criterion":"GRA"},
		{"quote":"I was born at 2008.","fix":"I was born in 2008.","why":"с годами — in","criterion":"GRA"},
		{"quote":"tink","fix":"think","why":"звук th","criterion":"PR"}],"corrected":"","next_band":[]}`
	at := now.Add(-48 * time.Hour)
	if _, err := pool.Exec(ctx, `INSERT INTO writing_checks (user_id, task, essay, words, source, lang, status, run_after, created_at, finished_at, feedback)
		VALUES ($1, 'task2', 'e', 250, 'text', 'ru', 'done', $2, $2, $2, $3)`, uid, at, fb); err != nil {
		t.Fatal(err)
	}
	pool.Exec(ctx, `INSERT INTO writing_checks (user_id, task, essay, words, source, lang, status, run_after, created_at)
		VALUES ($1, 'task2', 'e', 250, 'text', 'ru', 'queued', $2, $2)`, uid, now)

	r := do(t, h, "GET", "/api/drill", auth, "")
	tasks, _ := r.body["tasks"].([]any)
	if r.code != 200 || len(tasks) != drill.Bonus || r.body["total"] != float64(drill.PerDay) || r.body["done"] != 0.0 {
		t.Fatalf("день: %d %s", r.code, r.raw)
	}
	// Сначала свои ошибки (их повтор наступил), произношение не переносится; остальное — банк по слабым темам.
	first, second := tasks[0].(map[string]any), tasks[1].(map[string]any)
	if first["source"] != "writing" || second["source"] != "writing" || tasks[2].(map[string]any)["source"] != "bank" {
		t.Fatalf("порядок: %s", r.raw)
	}
	if first["topic"] != drill.Agreement || first["kind"] != drill.KindFix || first["answer"] != nil || first["why"] != nil {
		t.Fatalf("задание до ответа не раскрывает ответ: %v", first)
	}
	for _, x := range tasks[2:drill.PerDay] {
		if w := x.(map[string]any)["wrong"]; w == "Technology are changing our lives." || w == "I was born at 2008." {
			t.Fatalf("упражнение банка повторяет свою ошибку: %s", r.raw)
		}
	}
	// Бонус — фраза «Как говорят американцы»: что значит, 4 варианта; в счёт дня не входит.
	bonus := tasks[drill.PerDay].(map[string]any)
	if bonus["source"] != "slang" || bonus["kind"] != drill.KindChoice || len(bonus["options"].([]any)) != 4 {
		t.Fatalf("бонус: %v", bonus)
	}
	if again := do(t, h, "GET", "/api/drill", auth, ""); again.raw != r.raw {
		t.Fatal("день не должен пересобираться при повторном открытии")
	}

	// Верно — повтор через 3 дня; повторное нажатие отдаёт тот же итог и не двигает повтор дальше.
	r = do(t, h, "POST", "/api/drill/1/answer", auth, `{"answer":"technology is changing our lives"}`)
	if r.code != 200 || r.body["correct"] != true || r.body["done"] != 1.0 || r.body["why"] != "technology — ед. число" {
		t.Fatalf("ответ: %d %s", r.code, r.raw)
	}
	do(t, h, "POST", "/api/drill/1/answer", auth, `{"answer":"wrong"}`)
	var streak int
	var due time.Time
	pool.QueryRow(ctx, `SELECT streak, due_on FROM drill_items WHERE user_id = $1 AND topic = 'agreement'`, uid).Scan(&streak, &due)
	if streak != 1 || due.Format(time.DateOnly) != "2026-11-18" {
		t.Fatalf("после верного: серия %d, повтор %v", streak, due)
	}

	// Неверно на упражнении банка — оно становится ошибкой ученика с повтором завтра.
	r = do(t, h, "POST", "/api/drill/3/answer", auth, `{"answer":"???"}`)
	if r.code != 200 || r.body["correct"] != false || r.body["answer"] == "" {
		t.Fatalf("неверный ответ: %s", r.raw)
	}
	var bankItems int
	pool.QueryRow(ctx, `SELECT count(*) FROM drill_items WHERE user_id = $1 AND source = 'bank' AND due_on = '2026-11-16'`, uid).Scan(&bankItems)
	if bankItems != 1 {
		t.Fatalf("ошибка в банке не стала своей: %d", bankItems)
	}
	// Бонус неверно — фраза в повторении с завтра, счёт дня не меняется.
	r = do(t, h, "POST", fmt.Sprintf("/api/drill/%d/answer", drill.Bonus), auth, `{"answer":"???"}`)
	if r.code != 200 || r.body["correct"] != false || r.body["done"] != 2.0 {
		t.Fatalf("бонус: %s", r.raw)
	}
	var phraseDue time.Time
	pool.QueryRow(ctx, `SELECT due_on FROM slang_progress WHERE user_id = $1`, uid).Scan(&phraseDue)
	if phraseDue.Format(time.DateOnly) != "2026-11-16" {
		t.Fatalf("фраза в повторении: %v", phraseDue)
	}
	if r := do(t, h, "POST", "/api/drill/9/answer", auth, `{"answer":"x"}`); r.code != 404 {
		t.Fatalf("чужой номер: %d", r.code)
	}
	if r := do(t, h, "POST", "/api/drill/2/answer", initData(9302, ""), `{"answer":"x"}`); r.code != 404 {
		t.Fatalf("задание другого ученика: %d", r.code)
	}

	r = do(t, h, "GET", "/api/drill/summary", auth, "")
	today, _ := r.body["today"].(map[string]any)
	topics, _ := r.body["topics"].([]any)
	if r.code != 200 || today["done"] != 2.0 || today["right"] != 1.0 || len(topics) < 2 {
		t.Fatalf("итог: %d %s", r.code, r.raw)
	}

	// Следующий день — новые задания; три верных подряд — ошибка выучена.
	h2 := newHandler(t, Deps{Now: func() time.Time { return now.Add(24 * time.Hour) }})
	r = do(t, h2, "GET", "/api/drill", auth, "")
	if r.body["day"] != "2026-11-16" || r.body["done"] != 0.0 {
		t.Fatalf("новый день: %s", r.raw)
	}
	pool.Exec(ctx, `UPDATE drill_items SET streak = 2 WHERE user_id = $1 AND topic = 'prepositions' AND source = 'writing'`, uid)
	found := false
	for _, x := range r.body["tasks"].([]any) {
		task := x.(map[string]any)
		if task["topic"] != drill.Prepositions || task["source"] != "writing" {
			continue
		}
		found = true
		answer := "I was born in 2008."
		switch task["kind"] {
		case drill.KindGap:
			answer = "in"
		}
		res := do(t, h2, "POST", fmt.Sprintf("/api/drill/%v/answer", task["pos"]), auth, jsonOf(t, map[string]string{"answer": answer}))
		if res.body["correct"] != true || res.body["learned"] != true {
			t.Fatalf("третий верный: %s", res.raw)
		}
	}
	if !found {
		t.Fatalf("неотвеченная ошибка не пришла на следующий день: %s", r.raw)
	}
}

// Каждое упражнение банка — своей темы, и из него собираются все три вида заданий.
func TestDrillBank(t *testing.T) {
	rows, err := pool.Query(t.Context(), `SELECT topic, wrong, right_text, why->>'ru', why->>'uz', why->>'en' FROM drill_bank`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var topic, wrong, right, ru, uz, en string
		if err := rows.Scan(&topic, &wrong, &right, &ru, &uz, &en); err != nil {
			t.Fatal(err)
		}
		n++
		if got := drill.Classify(wrong, right); got != topic {
			t.Errorf("%q: тема %q, в банке %q", wrong, got, topic)
		}
		if ru == "" || uz == "" || en == "" {
			t.Errorf("%q: пояснение не на всех языках", wrong)
		}
		for i := range 3 {
			task := drill.Build(i, wrong, right, topic, 1)
			if task.Kind == drill.KindChoice && (len(task.Options) < 3 || !contains(task.Options, right)) {
				t.Errorf("%q: варианты %q", wrong, task.Options)
			}
			if task.Kind == drill.KindGap && !drill.Check(task.Answer, task.Answer, topic) {
				t.Errorf("%q: пропуск %+v", wrong, task)
			}
		}
	}
	if n < 40 {
		t.Fatalf("в банке %d упражнений", n)
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
