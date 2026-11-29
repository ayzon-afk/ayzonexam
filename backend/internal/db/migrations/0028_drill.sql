-- Тренажёр «Мои ошибки» (DECISIONS 2026-11-29): ошибки из разборов Writing и Speaking, 5 заданий в день,
-- повторение через 1, 3 и 7 дней. Задания собираются из пары «было → стало» без AI (internal/drill).

-- Свои упражнения по темам: ими добирается день, когда своих ошибок мало.
CREATE TABLE drill_bank (
    id         bigserial PRIMARY KEY,
    topic      text    NOT NULL CHECK (topic IN ('agreement', 'tenses', 'articles', 'prepositions', 'plurals',
                                                 'word_order', 'linking', 'spelling', 'vocabulary', 'punctuation')),
    wrong      text    NOT NULL,
    right_text text    NOT NULL,
    why        jsonb   NOT NULL, -- {"ru": …, "uz": …, "en": …}
    active     boolean NOT NULL DEFAULT true
);

-- Ошибка ученика — одна строка: из разбора (check_id и номер n) или упражнение банка, на котором он ошибся.
CREATE TABLE drill_items (
    id         bigserial PRIMARY KEY,
    user_id    bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    source     text        NOT NULL CHECK (source IN ('writing', 'speaking', 'bank')),
    check_id   bigint, -- writing_checks.id или speaking_checks.id
    n          smallint    NOT NULL DEFAULT 0,
    bank_id    bigint      REFERENCES drill_bank (id) ON DELETE CASCADE,
    quote      text        NOT NULL,
    fix        text        NOT NULL,
    why        text        NOT NULL DEFAULT '',
    topic      text        NOT NULL,
    streak     smallint    NOT NULL DEFAULT 0, -- верных ответов подряд; 3 — выучена
    due_on     date        NOT NULL,
    learned_on date,
    created_at timestamptz NOT NULL -- когда сделана ошибка (конец проверки)
);

CREATE UNIQUE INDEX drill_items_check ON drill_items (user_id, source, check_id, n) WHERE check_id IS NOT NULL;
CREATE UNIQUE INDEX drill_items_bank ON drill_items (user_id, bank_id) WHERE bank_id IS NOT NULL;
CREATE INDEX drill_items_due ON drill_items (user_id, due_on) WHERE learned_on IS NULL;

-- До какой проверки ошибки уже перенесены в тренажёр.
CREATE TABLE drill_sync (
    user_id     bigint PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    writing_id  bigint NOT NULL DEFAULT 0,
    speaking_id bigint NOT NULL DEFAULT 0
);

-- Задания дня: собираются при первом открытии за день и не меняются до полуночи по Ташкенту.
CREATE TABLE drill_tasks (
    user_id     bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    day         date        NOT NULL,
    pos         smallint    NOT NULL CHECK (pos >= 1),
    item_id     bigint      REFERENCES drill_items (id) ON DELETE SET NULL,
    bank_id     bigint      REFERENCES drill_bank (id) ON DELETE SET NULL,
    source      text        NOT NULL,
    topic       text        NOT NULL,
    kind        text        NOT NULL CHECK (kind IN ('fix', 'choice', 'gap')),
    body        jsonb       NOT NULL, -- drill.Task без ответа: text, wrong, options
    answer      text        NOT NULL,
    wrong       text        NOT NULL, -- пара, из которой собрано задание
    right_text  text        NOT NULL,
    why         text        NOT NULL DEFAULT '',
    given       text,
    correct     boolean,
    answered_at timestamptz,
    PRIMARY KEY (user_id, day, pos)
);

CREATE INDEX drill_tasks_bank ON drill_tasks (user_id, bank_id) WHERE bank_id IS NOT NULL;

INSERT INTO drill_bank (topic, wrong, right_text, why) VALUES
-- Артикли
('articles', 'She is best student in our class.', 'She is the best student in our class.', jsonb_build_object(
  'ru', 'Перед превосходной степенью нужен the.', 'uz', 'Orttirma darajadagi sifatdan oldin the qo‘yiladi.', 'en', 'Use the before a superlative.')),
('articles', 'I want to become a engineer.', 'I want to become an engineer.', jsonb_build_object(
  'ru', 'Перед словом на гласный звук — an.', 'uz', 'Unli tovush bilan boshlanadigan so‘zdan oldin an ishlatiladi.', 'en', 'Use an before a vowel sound.')),
('articles', 'The life is full of surprises.', 'Life is full of surprises.', jsonb_build_object(
  'ru', 'С отвлечёнными понятиями в общем смысле артикль не нужен.', 'uz', 'Umumiy ma’nodagi mavhum otlardan oldin artikl qo‘yilmaydi.', 'en', 'No article with abstract nouns used in a general sense.')),
('articles', 'My father is doctor.', 'My father is a doctor.', jsonb_build_object(
  'ru', 'Профессия в единственном числе — с a или an.', 'uz', 'Birlikdagi kasb nomidan oldin a yoki an kerak.', 'en', 'Use a or an with a job in the singular.')),
('articles', 'I play the football every weekend.', 'I play football every weekend.', jsonb_build_object(
  'ru', 'С видами спорта артикль не нужен.', 'uz', 'Sport turlari nomidan oldin artikl qo‘yilmaydi.', 'en', 'No article with the names of sports.')),
('articles', 'Sun rises in the east.', 'The sun rises in the east.', jsonb_build_object(
  'ru', 'То, что существует в одном экземпляре (sun, moon), — с the.', 'uz', 'Yagona narsalar (sun, moon) oldidan the qo‘yiladi.', 'en', 'Use the with unique things like the sun.')),
('articles', 'It was an useful lesson.', 'It was a useful lesson.', jsonb_build_object(
  'ru', 'useful начинается со звука [ju] — поэтому a.', 'uz', 'useful [ju] tovushi bilan boshlanadi — shuning uchun a.', 'en', 'Useful starts with a /j/ sound, so use a.')),
-- Предлоги
('prepositions', 'I was born at 2008.', 'I was born in 2008.', jsonb_build_object(
  'ru', 'С годами — in.', 'uz', 'Yillar bilan in ishlatiladi.', 'en', 'Use in with years.')),
('prepositions', 'We arrived to Tashkent at night.', 'We arrived in Tashkent at night.', jsonb_build_object(
  'ru', 'arrive in + город, arrive at + место (вокзал, школа).', 'uz', 'Shahar bilan arrive in, joy bilan arrive at.', 'en', 'Arrive in a city, arrive at a place.')),
('prepositions', 'It depends of the weather.', 'It depends on the weather.', jsonb_build_object(
  'ru', 'Правильно depend on.', 'uz', 'To‘g‘risi — depend on.', 'en', 'The verb is depend on.')),
('prepositions', 'I am good in math.', 'I am good at math.', jsonb_build_object(
  'ru', 'Уметь что-то хорошо — good at.', 'uz', 'Biror narsani yaxshi bilish — good at.', 'en', 'Use good at for skills.')),
('prepositions', 'The lesson starts on 9 o''clock.', 'The lesson starts at 9 o''clock.', jsonb_build_object(
  'ru', 'С временем по часам — at.', 'uz', 'Soat bilan at ishlatiladi.', 'en', 'Use at with clock times.')),
('prepositions', 'I am interested about history.', 'I am interested in history.', jsonb_build_object(
  'ru', 'Интересоваться чем-то — interested in.', 'uz', 'Biror narsaga qiziqish — interested in.', 'en', 'The phrase is interested in.')),
('prepositions', 'We discussed about the problem.', 'We discussed the problem.', jsonb_build_object(
  'ru', 'После discuss предлог не нужен.', 'uz', 'discuss fe’lidan keyin predlog kerak emas.', 'en', 'Discuss takes no preposition.')),
-- Времена
('tenses', 'I have seen him yesterday.', 'I saw him yesterday.', jsonb_build_object(
  'ru', 'С yesterday — Past Simple, а не Present Perfect.', 'uz', 'yesterday bilan Present Perfect emas, Past Simple ishlatiladi.', 'en', 'Use the past simple with yesterday.')),
('tenses', 'I live in Tashkent since 2015.', 'I have lived in Tashkent since 2015.', jsonb_build_object(
  'ru', 'С since (с какого-то момента до сейчас) — Present Perfect.', 'uz', 'since bilan Present Perfect ishlatiladi.', 'en', 'Use the present perfect with since.')),
('tenses', 'Yesterday I go to the cinema.', 'Yesterday I went to the cinema.', jsonb_build_object(
  'ru', 'Прошедшее время: go → went.', 'uz', 'O‘tgan zamon: go → went.', 'en', 'Past tense: go → went.')),
('tenses', 'Last year she visit her grandmother.', 'Last year she visited her grandmother.', jsonb_build_object(
  'ru', 'Last year — прошлое, нужен глагол с -ed.', 'uz', 'Last year — o‘tgan zamon, fe’lga -ed qo‘shiladi.', 'en', 'Last year needs the past tense: visited.')),
('tenses', 'I am knowing the answer.', 'I know the answer.', jsonb_build_object(
  'ru', 'know не употребляется в Continuous.', 'uz', 'know fe’li Continuous zamonida ishlatilmaydi.', 'en', 'Know is not used in continuous tenses.')),
('tenses', 'If it will rain, we will stay at home.', 'If it rains, we will stay at home.', jsonb_build_object(
  'ru', 'После if — Present Simple, а не will.', 'uz', 'if dan keyin will emas, Present Simple ishlatiladi.', 'en', 'Use the present simple after if, not will.')),
('tenses', 'She is working here for three years.', 'She has been working here for three years.', jsonb_build_object(
  'ru', 'for + срок до сейчас — Present Perfect Continuous.', 'uz', 'Hozirgacha davom etgan muddat bilan Present Perfect Continuous ishlatiladi.', 'en', 'Use the present perfect continuous for a period up to now.')),
-- Согласование подлежащего и сказуемого
('agreement', 'Technology are changing our lives.', 'Technology is changing our lives.', jsonb_build_object(
  'ru', 'technology — единственное число, значит is.', 'uz', 'technology — birlik, shuning uchun is.', 'en', 'Technology is singular, so use is.')),
('agreement', 'He go to school by bus.', 'He goes to school by bus.', jsonb_build_object(
  'ru', 'После he, she, it в Present Simple глагол с -s.', 'uz', 'he, she, it dan keyin Present Simple da fe’lga -s qo‘shiladi.', 'en', 'Add -s after he, she, it in the present simple.')),
('agreement', 'There is many problems in big cities.', 'There are many problems in big cities.', jsonb_build_object(
  'ru', 'problems — множественное число: there are.', 'uz', 'problems — ko‘plik: there are.', 'en', 'Problems is plural: there are.')),
('agreement', 'My friends lives in Samarkand.', 'My friends live in Samarkand.', jsonb_build_object(
  'ru', 'friends — множественное число, глагол без -s.', 'uz', 'friends — ko‘plik, fe’lga -s qo‘shilmaydi.', 'en', 'Friends is plural, so no -s on the verb.')),
('agreement', 'Everyone have a phone now.', 'Everyone has a phone now.', jsonb_build_object(
  'ru', 'everyone — единственное число: has.', 'uz', 'everyone — birlik: has.', 'en', 'Everyone is singular: has.')),
('agreement', 'She don''t like coffee.', 'She doesn''t like coffee.', jsonb_build_object(
  'ru', 'С he, she, it — doesn’t.', 'uz', 'he, she, it bilan doesn’t ishlatiladi.', 'en', 'Use doesn’t with he, she, it.')),
('agreement', 'The number of cars are growing.', 'The number of cars is growing.', jsonb_build_object(
  'ru', 'Подлежащее — the number (одно число), значит is.', 'uz', 'Ega — the number (birlik), shuning uchun is.', 'en', 'The subject is the number, which is singular.')),
-- Единственное и множественное число
('plurals', 'There are many student in our school.', 'There are many students in our school.', jsonb_build_object(
  'ru', 'После many — множественное число.', 'uz', 'many dan keyin ot ko‘plikda bo‘ladi.', 'en', 'Use a plural noun after many.')),
('plurals', 'I have two brother.', 'I have two brothers.', jsonb_build_object(
  'ru', 'Два и больше — множественное число.', 'uz', 'Ikki va undan ko‘p — ko‘plik.', 'en', 'Two or more needs a plural noun.')),
('plurals', 'She gave me some useful informations.', 'She gave me some useful information.', jsonb_build_object(
  'ru', 'information — неисчисляемое, без -s.', 'uz', 'information — sanalmaydigan ot, -s qo‘shilmaydi.', 'en', 'Information is uncountable: no -s.')),
('plurals', 'Childrens like playing outside.', 'Children like playing outside.', jsonb_build_object(
  'ru', 'children — уже множественное число.', 'uz', 'children — o‘zi ko‘plik shakli.', 'en', 'Children is already plural.')),
('plurals', 'It is one of the best city in the world.', 'It is one of the best cities in the world.', jsonb_build_object(
  'ru', 'one of the … — дальше множественное число.', 'uz', 'one of the … dan keyin ot ko‘plikda bo‘ladi.', 'en', 'After one of the, use a plural noun.')),
-- Порядок слов
('word_order', 'I like very much football.', 'I like football very much.', jsonb_build_object(
  'ru', 'very much ставится после дополнения.', 'uz', 'very much to‘ldiruvchidan keyin keladi.', 'en', 'Very much goes after the object.')),
('word_order', 'She always is late.', 'She is always late.', jsonb_build_object(
  'ru', 'Наречия частоты — после to be.', 'uz', 'Takrorlik ravishlari to be dan keyin keladi.', 'en', 'Adverbs of frequency go after be.')),
('word_order', 'Can you tell me where is the station?', 'Can you tell me where the station is?', jsonb_build_object(
  'ru', 'В косвенном вопросе — прямой порядок слов.', 'uz', 'Bilvosita savolda so‘z tartibi darak gapdagidek.', 'en', 'Indirect questions use statement word order.')),
('word_order', 'We go often to the park.', 'We often go to the park.', jsonb_build_object(
  'ru', 'often — перед основным глаголом.', 'uz', 'often asosiy fe’ldan oldin keladi.', 'en', 'Often goes before the main verb.')),
('word_order', 'They bought a house big.', 'They bought a big house.', jsonb_build_object(
  'ru', 'Прилагательное — перед существительным.', 'uz', 'Sifat otdan oldin keladi.', 'en', 'Adjectives go before the noun.')),
-- Связки
('linking', 'Although it was raining, but we went out.', 'Although it was raining, we went out.', jsonb_build_object(
  'ru', 'although и but вместе не ставятся — нужно одно.', 'uz', 'although va but birga ishlatilmaydi — bittasi kifoya.', 'en', 'Use although or but, not both.')),
('linking', 'Despite it was cold, we swam in the lake.', 'Although it was cold, we swam in the lake.', jsonb_build_object(
  'ru', 'despite — перед существительным; перед предложением — although.', 'uz', 'despite otdan oldin keladi; gapdan oldin — although.', 'en', 'Despite goes before a noun; before a clause use although.')),
('linking', 'She studied hard, however she failed.', 'She studied hard, but she failed.', jsonb_build_object(
  'ru', 'however после запятой два предложения не соединяет — нужно but.', 'uz', 'however vergul bilan ikki gapni bog‘lamaydi — but kerak.', 'en', 'However cannot join two clauses after a comma; use but.')),
-- Орфография
('spelling', 'I recieved a letter from my friend.', 'I received a letter from my friend.', jsonb_build_object(
  'ru', 'После c пишется ei: received.', 'uz', 'c dan keyin ei yoziladi: received.', 'en', 'After c, write ei: received.')),
('spelling', 'It is very importent to study every day.', 'It is very important to study every day.', jsonb_build_object(
  'ru', 'Пишется important.', 'uz', 'To‘g‘ri yozilishi — important.', 'en', 'The spelling is important.')),
('spelling', 'Education is necesary for everyone.', 'Education is necessary for everyone.', jsonb_build_object(
  'ru', 'necessary — одна c и две s.', 'uz', 'necessary — bitta c va ikkita s.', 'en', 'Necessary has one c and two s.')),
('spelling', 'I beleive that this is true.', 'I believe that this is true.', jsonb_build_object(
  'ru', 'Пишется believe.', 'uz', 'To‘g‘ri yozilishi — believe.', 'en', 'The spelling is believe.')),
-- Выбор слова
('vocabulary', 'I did a mistake in the test.', 'I made a mistake in the test.', jsonb_build_object(
  'ru', 'Устойчивое сочетание — make a mistake.', 'uz', 'Turg‘un birikma — make a mistake.', 'en', 'The collocation is make a mistake.')),
('vocabulary', 'He said me the truth.', 'He told me the truth.', jsonb_build_object(
  'ru', 'tell someone — сказать кому-то; say без «кому».', 'uz', 'tell someone — kimgadir aytmoq; say bilan «kimga» qo‘yilmaydi.', 'en', 'Tell someone something; say does not take a person.')),
('vocabulary', 'Can you borrow me your pen?', 'Can you lend me your pen?', jsonb_build_object(
  'ru', 'lend — дать на время, borrow — взять на время.', 'uz', 'lend — vaqtincha bermoq, borrow — vaqtincha olmoq.', 'en', 'Lend means give; borrow means take.')),
('vocabulary', 'The film was very bored.', 'The film was very boring.', jsonb_build_object(
  'ru', 'boring — какой предмет, bored — что чувствует человек.', 'uz', 'boring — narsa qanday, bored — odam nima his qiladi.', 'en', 'Boring describes the thing; bored describes how you feel.')),
('vocabulary', 'I want to make my homework now.', 'I want to do my homework now.', jsonb_build_object(
  'ru', 'Устойчивое сочетание — do homework.', 'uz', 'Turg‘un birikma — do homework.', 'en', 'The collocation is do homework.')),
-- Пунктуация
('punctuation', 'However I disagree with this view.', 'However, I disagree with this view.', jsonb_build_object(
  'ru', 'После вводного however — запятая.', 'uz', 'Gap boshidagi however dan keyin vergul qo‘yiladi.', 'en', 'Put a comma after however at the start.')),
('punctuation', 'In my opinion this is wrong.', 'In my opinion, this is wrong.', jsonb_build_object(
  'ru', 'После in my opinion в начале — запятая.', 'uz', 'Gap boshidagi in my opinion dan keyin vergul qo‘yiladi.', 'en', 'Put a comma after in my opinion.')),
('punctuation', 'Firstly it is cheap.', 'Firstly, it is cheap.', jsonb_build_object(
  'ru', 'После firstly, secondly — запятая.', 'uz', 'firstly, secondly dan keyin vergul qo‘yiladi.', 'en', 'Put a comma after firstly and secondly.'));
