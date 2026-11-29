-- «Перепиши на 7.0» (DECISIONS 2026-11-29): слабые предложения эссе, переписанные AI на балл выше, — один
-- запрос на проверку по первой кнопке ученика, дальше — из базы.
CREATE TABLE writing_rewrites (
    check_id   bigint       PRIMARY KEY REFERENCES writing_checks (id) ON DELETE CASCADE,
    target     numeric(2,1) NOT NULL,
    items      jsonb        NOT NULL, -- [{"original", "rewrite", "changes": [...]}]
    model      text         NOT NULL DEFAULT '',
    created_at timestamptz  NOT NULL DEFAULT now()
);
