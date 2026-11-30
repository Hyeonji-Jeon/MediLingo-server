-- Verify @@GLOBAL.tidb_enable_check_constraint is ON before applying.
-- Apply to the existing TiDB schema only. The local MariaDB already has this change.
ALTER TABLE card_translations
    ADD COLUMN display_yn INT NOT NULL DEFAULT 1 COMMENT '표시여부 (0: 미사용, 1: 사용)';

ALTER TABLE card_translations
    ADD CONSTRAINT chk_display_yn CHECK (display_yn IN (0, 1));
