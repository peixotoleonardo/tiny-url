CREATE TABLE links (
    id BIGSERIAL PRIMARY KEY,
    original_url TEXT,
    redirect_code SMALLINT NOT NULL DEFAULT 301
)

