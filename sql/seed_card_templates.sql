-- Run against the MediLingo database using a UTF-8 client connection.
-- Preserve existing rows and their activation settings. MariaDB assigns reg_at.
SET NAMES utf8mb4;

INSERT INTO card_templates (template_id, template_name, template_key, active_yn)
SELECT ids.max_id + seed.id_offset, seed.template_name, seed.template_key, 1
FROM (
    SELECT 1 AS id_offset, '흑백 인쇄용' AS template_name, 'print-monochrome' AS template_key
    UNION ALL SELECT 2, '심플 컬러형', 'simple-color'
    UNION ALL SELECT 3, '테두리 강조형', 'border-accent'
) AS seed
CROSS JOIN (
    SELECT GREATEST(COALESCE(MAX(template_id), 0), 0) AS max_id FROM card_templates
) AS ids
LEFT JOIN card_templates AS saved_template ON saved_template.template_key = seed.template_key
WHERE saved_template.template_id IS NULL;
