-- histories テーブル: リクエスト履歴を保存
CREATE TABLE IF NOT EXISTS histories (
    id          TEXT PRIMARY KEY,
    method      TEXT NOT NULL,
    url         TEXT NOT NULL,
    req_headers TEXT NOT NULL,  -- JSON
    req_body    TEXT,
    status_code INTEGER NOT NULL,
    res_headers TEXT NOT NULL,  -- JSON
    res_body    TEXT,
    duration_ms INTEGER NOT NULL,
    test_result TEXT,           -- JSON (nullable)
    timestamp   TEXT NOT NULL   -- ISO 8601
);

CREATE INDEX IF NOT EXISTS idx_histories_timestamp ON histories(timestamp DESC);

-- secrets テーブル: シークレット変数を保存
CREATE TABLE IF NOT EXISTS secrets (
    environment_id TEXT NOT NULL,
    key            TEXT NOT NULL,
    value          TEXT NOT NULL,
    PRIMARY KEY (environment_id, key)
);

-- app_state テーブル: アプリケーションの状態を保存
CREATE TABLE IF NOT EXISTS app_state (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
