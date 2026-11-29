package drill

import "time"

// Повторение по расписанию: ошибся — снова завтра; верно — через 3 дня, потом через 7; три верных ответа
// подряд — ошибка выучена и больше не приходит. Новая ошибка из разбора — тоже «ошибся»: завтра.

// Learned — сколько верных ответов подряд нужно, чтобы ошибка считалась выученной.
const Learned = 3

var afterRight = []int{3, 7} // дней до повтора после 1-го и 2-го верного ответа подряд

// Next — новая серия верных ответов, день следующего повтора и выучена ли ошибка.
func Next(streak int, correct bool, today time.Time) (int, time.Time, bool) {
	if !correct {
		return 0, today.AddDate(0, 0, 1), false
	}
	streak++
	if streak >= Learned {
		return streak, today, true
	}
	return streak, today.AddDate(0, 0, afterRight[streak-1]), false
}

var tashkent = time.FixedZone("UZT", 5*3600)

// Day — день по Ташкенту как дата (полночь UTC): так её отдаёт и принимает столбец date.
func Day(t time.Time) time.Time {
	t = t.In(tashkent)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
