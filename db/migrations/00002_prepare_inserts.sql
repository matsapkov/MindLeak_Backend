-- +goose Up
-- +goose StatementBegin

-- Наполнение таблицы topic
INSERT INTO topic (topic_id, title) VALUES
                                        (7, 'Инвестиции'),
                                        (6, 'Личный опыт'),
                                        (9, 'Образование'),
                                        (5, 'AI'),
                                        (3, 'Деньги'),
                                        (0, 'Без темы'),
                                        (4, 'Путешествия'),
                                        (8, 'Карьера'),
                                        (2, 'Маркетинг'),
                                        (1, 'Сервисы')
ON CONFLICT (topic_id) DO NOTHING;

CREATE TYPE appeal_status AS ENUM ('created', 'in_work', 'solved');

CREATE TABLE appeal_category (
    category_id INT PRIMARY KEY,
    name TEXT UNIQUE NOT NULL
);

CREATE TABLE appeal (
    appeal_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    creator_id UUID REFERENCES "user"(user_id) ON DELETE CASCADE,
    email_registered TEXT NOT NULL,
    category_id INT NOT NULL REFERENCES appeal_category(category_id),
    status appeal_status NOT NULL DEFAULT 'created',
    problem_description TEXT NOT NULL,
    name TEXT NOT NULL,
    email_for_connect TEXT NOT NULL,
    screenshot_url TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_appeal_creator_created ON appeal (creator_id, created_at DESC);

CREATE TRIGGER trg_appeal_updated_at
    BEFORE UPDATE ON appeal
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

INSERT INTO appeal_category (category_id, name) VALUES
    (1, 'Баг или техническая проблема'),
    (2, 'Проблема с аккаунтом/авторизацией'),
    (3, 'Предложение по функционалу'),
    (4, 'Вопрос по использованию сервиса'),
    (5, 'Жалоба или обратная связь'),
    (6, 'Другое');

-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin

DROP TABLE appeal;
DROP TABLE appeal_category;
DROP TYPE appeal_status;

-- Внешний ключ остановит откат, если рубрики уже используются.
DELETE FROM topic
WHERE topic_id IN (0,1,2,3,4,5,6,7,8,9);

-- +goose StatementEnd
