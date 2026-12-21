-- TiDB Cloud Starter (MySQL compatible). Use only on an empty target database.
-- Complete the TIDB_IMPORT.md preflight first. Seed rows preserve the MariaDB values.
SET NAMES utf8mb4;

CREATE TABLE card_templates (
    template_id INT NOT NULL,
    template_name VARCHAR(100) NOT NULL,
    template_key VARCHAR(100) DEFAULT NULL,
    active_yn TINYINT NOT NULL,
    reg_at BIGINT NOT NULL,
    mod_at BIGINT DEFAULT NULL,
    PRIMARY KEY (template_id),
    UNIQUE KEY uk_card_templates_template_key (template_key),
    CONSTRAINT chk_card_templates_active_yn CHECK (active_yn IN (0, 1))
) ENGINE=InnoDB DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;

CREATE TABLE card_details (
    card_id INT NOT NULL,
    template_id INT NOT NULL,
    medi_name VARCHAR(100) NOT NULL,
    category VARCHAR(100) DEFAULT NULL,
    quantity VARCHAR(100) NULL DEFAULT NULL,
    capacity VARCHAR(100) DEFAULT NULL,
    price INT NOT NULL,
    discount_price INT NULL DEFAULT NULL,
    description_ko VARCHAR(500) NOT NULL,
    ko_display_yn INT NOT NULL DEFAULT 1 COMMENT '한국어 표시여부 (0: 미사용, 1: 사용)',
    width DECIMAL(6,2) NOT NULL,
    height DECIMAL(6,2) NOT NULL,
    reg_at BIGINT NOT NULL,
    mod_at BIGINT DEFAULT NULL,
    PRIMARY KEY (card_id),
    KEY fk_card_details_template (template_id),
    CONSTRAINT fk_card_details_template FOREIGN KEY (template_id) REFERENCES card_templates (template_id),
    CONSTRAINT chk_ko_display_yn CHECK (ko_display_yn IN (0, 1))
) ENGINE=InnoDB DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;

CREATE TABLE card_translations (
    translation_id INT NOT NULL,
    card_id INT NOT NULL,
    language_code INT NOT NULL,
    description VARCHAR(500) NOT NULL,
    display_yn INT NOT NULL DEFAULT 1 COMMENT '표시여부 (0: 미사용, 1: 사용)',
    PRIMARY KEY (translation_id),
    KEY fk_card_translations_card (card_id),
    CONSTRAINT fk_card_translations_card FOREIGN KEY (card_id) REFERENCES card_details (card_id),
    CONSTRAINT chk_card_translations_language_code CHECK (language_code IN (0, 1, 2)),
    CONSTRAINT chk_display_yn CHECK (display_yn IN (0, 1))
) ENGINE=InnoDB DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;

CREATE TABLE login_attempts (
    attempt_key CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    attempt_count INT UNSIGNED NOT NULL,
    expires_at BIGINT NOT NULL,
    PRIMARY KEY (attempt_key),
    KEY idx_login_attempts_expires_at (expires_at)
) ENGINE=InnoDB;

CREATE TABLE translation_monthly_usage (
    provider VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    usage_month CHAR(7) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    reserved_chars BIGINT UNSIGNED NOT NULL,
    reg_at BIGINT NOT NULL,
    mod_at BIGINT NOT NULL,
    PRIMARY KEY (provider, usage_month)
) ENGINE=InnoDB;

INSERT INTO card_templates (template_id, template_name, template_key, active_yn, reg_at, mod_at)
VALUES
    (1, '청록 헤더형', 'shelf-teal', 1, 1795691455, NULL),
    (2, '코랄 중앙형', 'shelf-coral', 1, 1795691455, NULL),
    (3, '네이비 가격표형', 'shelf-navy', 1, 1795691455, NULL),
    (4, '분홍 헤더형', 'shelf-pink', 1, UNIX_TIMESTAMP(), NULL),
    (5, '주황 헤더형', 'shelf-orange', 1, UNIX_TIMESTAMP(), NULL);
