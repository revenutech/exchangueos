# 000015 dpop_replay (MS-024r 1.8). Each query must return t.
# the table exists with the tenant-scoped key
SELECT count(*) = 1 FROM information_schema.tables WHERE table_name = 'dpop_replay'
SELECT count(*) = 2 FROM information_schema.key_column_usage WHERE table_name = 'dpop_replay' AND constraint_name = 'pk_dpop_replay'
# row-level TTL on expires_at
SELECT create_statement LIKE '%ttl_expiration_expression%expires_at%' FROM [SHOW CREATE TABLE dpop_replay]
