-- Run as administrator after creating the table. Substitute the existing prefix.
GRANT SELECT, INSERT, UPDATE, DELETE ON medilingo.login_attempts
    TO '<INSTANCE_PREFIX>.medilingo_render'@'%';
SHOW GRANTS FOR '<INSTANCE_PREFIX>.medilingo_render'@'%';
