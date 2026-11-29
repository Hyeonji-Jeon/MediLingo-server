-- Run as administrator after creating the usage table. Substitute the existing prefix.
GRANT SELECT, INSERT, UPDATE ON medilingo.translation_monthly_usage
    TO '<INSTANCE_PREFIX>.medilingo_render'@'%';
SHOW GRANTS FOR '<INSTANCE_PREFIX>.medilingo_render'@'%';
