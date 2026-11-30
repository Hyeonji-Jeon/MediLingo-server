-- Verify @@GLOBAL.tidb_enable_check_constraint is ON before applying.
ALTER TABLE card_details
    ADD COLUMN ko_display_yn INT NOT NULL DEFAULT 1
    COMMENT '한국어 표시여부 (0: 미사용, 1: 사용)' AFTER description_ko;

ALTER TABLE card_details
    ADD CONSTRAINT chk_ko_display_yn CHECK (ko_display_yn IN (0, 1));
