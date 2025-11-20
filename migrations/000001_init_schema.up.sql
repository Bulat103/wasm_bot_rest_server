-- enum-ы для статусов
CREATE TYPE bot_status AS ENUM ('active', 'inactive');
CREATE TYPE wasm_status AS ENUM ('testing', 'production', 'psi');

-- базовая таблица пользователей (упрощённо, можно расширять под себя)
CREATE TABLE users (
    id          UUID PRIMARY KEY,
    name        TEXT NOT NULL,
    email       TEXT UNIQUE
);

-- боты
CREATE TABLE bots (
    id          UUID PRIMARY KEY,
    name        TEXT        NOT NULL,
    description TEXT,
    status      bot_status  NOT NULL DEFAULT 'inactive',

    owner_id    UUID        NOT NULL REFERENCES users(id),
    creator_id  UUID        NOT NULL REFERENCES users(id),

    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- версии wasm для бота
CREATE TABLE wasm_versions (
    id             UUID PRIMARY KEY,
    bot_id         UUID        NOT NULL REFERENCES bots(id) ON DELETE CASCADE,
    link           TEXT        NOT NULL,
    status         wasm_status NOT NULL,

    created_by     UUID        NOT NULL REFERENCES users(id),
    updated_by     UUID        NOT NULL REFERENCES users(id),

    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    image_support  BOOLEAN     NOT NULL DEFAULT FALSE,
    owned_by       TEXT        NOT NULL -- либо UUID, если это user/org
);

-- удобные индексы
CREATE INDEX idx_wasm_versions_bot_id ON wasm_versions(bot_id);
CREATE INDEX idx_bots_status ON bots(status);
CREATE INDEX idx_wasm_versions_status ON wasm_versions(status);
