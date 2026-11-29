-- Run manually with the TiDB schema administrator, with medilingo selected.
CREATE TABLE IF NOT EXISTS translation_monthly_usage (
    provider VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    usage_month CHAR(7) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    reserved_chars BIGINT UNSIGNED NOT NULL,
    reg_at BIGINT NOT NULL,
    mod_at BIGINT NOT NULL,
    PRIMARY KEY (provider, usage_month)
) ENGINE=InnoDB;
