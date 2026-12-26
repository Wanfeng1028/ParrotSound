-- ParrotSound Go 后端初始化（与 GORM AutoMigrate 对齐，Docker 首次启动可选用）
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    username VARCHAR(100) DEFAULT '',
    phone VARCHAR(50) DEFAULT '',
    age VARCHAR(20) DEFAULT '',
    gender VARCHAR(20) DEFAULT '未设置',
    avatar_url VARCHAR(500) DEFAULT '',
    security_answers JSONB,
    role VARCHAR(20) DEFAULT 'user',
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS voices (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL DEFAULT 0,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    tag VARCHAR(50),
    language VARCHAR(10) DEFAULT 'cn',
    visibility VARCHAR(20) DEFAULT 'private',
    cover_url VARCHAR(500),
    sample_audio_url VARCHAR(500),
    play_count INT DEFAULT 0,
    like_count INT DEFAULT 0,
    favorite_count INT DEFAULT 0,
    use_count INT DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_voices_user ON voices(user_id);
CREATE INDEX IF NOT EXISTS idx_voices_name_trgm ON voices USING GIN (name gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_voices_desc_trgm ON voices USING GIN (description gin_trgm_ops);

CREATE TABLE IF NOT EXISTS jobs (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    type VARCHAR(20) NOT NULL DEFAULT 'audio',
    title VARCHAR(200),
    text TEXT,
    voice_id BIGINT,
    voice_name VARCHAR(100),
    status VARCHAR(20) DEFAULT 'completed',
    audio_url VARCHAR(500),
    settings JSONB,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_jobs_user_type ON jobs(user_id, type);

CREATE TABLE IF NOT EXISTS teaching_projects (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    title VARCHAR(200) NOT NULL,
    script TEXT,
    ratio VARCHAR(10) DEFAULT '16:9',
    resolution VARCHAR(10) DEFAULT '1080P',
    bitrate VARCHAR(20) DEFAULT 'default',
    subtitle_enabled BOOLEAN DEFAULT TRUE,
    voice_id BIGINT,
    voice_name VARCHAR(100),
    speaker_id VARCHAR(100),
    speaker_name VARCHAR(100),
    background_id VARCHAR(100),
    background_name VARCHAR(100),
    status VARCHAR(20) DEFAULT 'draft',
    mode VARCHAR(20) DEFAULT 'course',
    slides JSONB,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS tasks (
    id VARCHAR(36) PRIMARY KEY,
    type VARCHAR(50) NOT NULL,
    user_id BIGINT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'queued',
    progress INT DEFAULT 0,
    payload JSONB,
    result JSONB,
    error TEXT,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_tasks_type_status_updated ON tasks(type, status, updated_at);

CREATE TABLE IF NOT EXISTS notifications (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    type VARCHAR(20) DEFAULT 'info',
    title VARCHAR(200),
    "desc" TEXT,
    is_read BOOLEAN DEFAULT FALSE,
    event_id VARCHAR(64),
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_notifications_event ON notifications(event_id) WHERE event_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_notifications_user_read ON notifications(user_id, is_read);

CREATE TABLE IF NOT EXISTS interactions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    actor_id BIGINT NOT NULL,
    voice_id BIGINT NOT NULL,
    type VARCHAR(20) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uk_interaction UNIQUE (user_id, actor_id, voice_id, type)
);

CREATE TABLE IF NOT EXISTS feedbacks (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    usage_time VARCHAR(50) DEFAULT '不到 1 个月',
    content TEXT NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS tutorials (
    id BIGSERIAL PRIMARY KEY,
    category VARCHAR(50),
    title VARCHAR(200) NOT NULL,
    duration VARCHAR(20),
    cover VARCHAR(500),
    summary TEXT,
    content TEXT,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS admins (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(100) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    phone VARCHAR(50),
    age VARCHAR(20),
    gender VARCHAR(20) DEFAULT '未设置',
    avatar_url VARCHAR(500),
    security_answers JSONB,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS event_outbox (
    id BIGSERIAL PRIMARY KEY,
    event_type VARCHAR(50) NOT NULL,
    payload JSONB NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    published_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_event_outbox_status ON event_outbox(status);
