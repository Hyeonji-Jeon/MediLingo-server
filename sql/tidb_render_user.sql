-- Run manually in TiDB using the schema administrator.
-- Replace both placeholders in the SQL editor. Keep the actual password out of Git.
CREATE USER '<INSTANCE_PREFIX>.medilingo_render'@'%'
    IDENTIFIED BY '<GENERATED_PASSWORD>' REQUIRE SSL;

GRANT SELECT ON medilingo.card_templates TO '<INSTANCE_PREFIX>.medilingo_render'@'%';
GRANT SELECT, INSERT, UPDATE, DELETE ON medilingo.card_details TO '<INSTANCE_PREFIX>.medilingo_render'@'%';
GRANT SELECT, INSERT, DELETE ON medilingo.card_translations TO '<INSTANCE_PREFIX>.medilingo_render'@'%';
GRANT SELECT, INSERT, UPDATE, DELETE ON medilingo.login_attempts TO '<INSTANCE_PREFIX>.medilingo_render'@'%';
GRANT SELECT, INSERT, UPDATE ON medilingo.translation_monthly_usage TO '<INSTANCE_PREFIX>.medilingo_render'@'%';

SHOW GRANTS FOR '<INSTANCE_PREFIX>.medilingo_render'@'%';
