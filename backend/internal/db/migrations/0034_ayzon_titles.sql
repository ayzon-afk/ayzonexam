-- Тесты канала под своим именем (ROADMAP, этап 38): «Volume 10 · Test 8 · Reading» → «AYZON Test N · Reading».
-- N — по тому и номеру теста, у Listening и Reading одного теста — один; код канала остаётся в source (админка).
-- Тот же запрос — channelTitles в internal/api/testimport.go: новая загрузка нумерует заново.
UPDATE tests t SET title = 'AYZON Test ' || r.n || CASE t.kind WHEN 'listening' THEN ' · Listening' ELSE ' · Reading' END
FROM (SELECT id, dense_rank() OVER (ORDER BY substr(source, 2, 2)::int, substr(split_part(source, '-', 2), 2)::int) AS n
	FROM tests WHERE source ~ '^V[0-9]{2}-T[0-9]+-[LR]$') r
WHERE t.id = r.id;
