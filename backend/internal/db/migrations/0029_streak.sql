-- Серия дней и напоминания ботом (DECISIONS 2026-11-29): день засчитан, когда сделаны все задания тренажёра.

-- false — ученик выключил напоминания о заданиях дня (в профиле или кнопкой под сообщением бота).
ALTER TABLE users ADD COLUMN drill_remind boolean NOT NULL DEFAULT true;
-- Кто уже выключил вопрос дня, не хотел утренних сообщений — напоминания у него тоже выключены.
UPDATE users SET drill_remind = daily_q;

-- Заготовка платной «заморозки серии»: сколько заморозок у ученика и какие дни ими закрыты. Работает только
-- при STREAK_FREEZE=1 на сервере; по умолчанию выключена.
ALTER TABLE users ADD COLUMN streak_freezes integer NOT NULL DEFAULT 0 CHECK (streak_freezes >= 0);

CREATE TABLE streak_frozen (
    user_id bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    day     date   NOT NULL,
    PRIMARY KEY (user_id, day)
);

-- Вечерняя рассылка за день — одна, как daily_sends: строка занимается до отправки.
CREATE TABLE remind_sends (
    day  date        NOT NULL,
    kind text        NOT NULL,
    sent integer     NOT NULL DEFAULT 0,
    at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (day, kind)
);
