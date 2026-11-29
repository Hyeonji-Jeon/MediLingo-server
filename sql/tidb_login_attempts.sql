-- Apply once with the TiDB schema administrator, with medilingo selected.
CREATE TABLE IF NOT EXISTS login_attempts (
    attempt_key CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    attempt_count INT UNSIGNED NOT NULL,
    expires_at BIGINT NOT NULL,
    PRIMARY KEY (attempt_key),
    KEY idx_login_attempts_expires_at (expires_at)
) ENGINE=InnoDB;
