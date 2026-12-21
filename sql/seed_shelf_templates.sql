-- Run against the MediLingo database using a UTF-8 client connection.
SET NAMES utf8mb4;

INSERT INTO card_templates (template_id, template_name, template_key, active_yn, reg_at)
SELECT ids.max_id + seed.id_offset, seed.template_name, seed.template_key, 1, UNIX_TIMESTAMP()
FROM (
    SELECT 1 AS id_offset, '청록 헤더형' AS template_name, 'shelf-teal' AS template_key
    UNION ALL SELECT 2, '코랄 중앙형', 'shelf-coral'
    UNION ALL SELECT 3, '네이비 가격표형', 'shelf-navy'
    UNION ALL SELECT 4, '분홍 헤더형', 'shelf-pink'
    UNION ALL SELECT 5, '주황 헤더형', 'shelf-orange'
) AS seed
CROSS JOIN (
    SELECT GREATEST(COALESCE(MAX(template_id), 0), 0) AS max_id FROM card_templates
) AS ids
LEFT JOIN card_templates AS saved_template ON saved_template.template_key = seed.template_key
WHERE saved_template.template_id IS NULL;
