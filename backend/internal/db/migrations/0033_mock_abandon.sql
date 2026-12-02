-- Mock, закрытый учеником без балла («Начать заново», ROADMAP этап 36): незаконченный mock больше не держит
-- ученика навсегда. В истории и списке прошлых не показывается; в лимит Premium засчитан, как начатый.
ALTER TABLE mocks DROP CONSTRAINT mocks_status_check;
ALTER TABLE mocks ADD CONSTRAINT mocks_status_check CHECK (status IN ('active', 'done', 'abandoned'));
