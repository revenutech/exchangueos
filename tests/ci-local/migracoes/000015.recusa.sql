# 000015 (MS-024r 1.8): «<constraint> | <sql>» must be refused by <constraint>; «ok | <sql>» must pass.
# Synthetic fixture only (fixed UUIDs, no real data); every line ends in ROLLBACK.
# one proof, once
ok | BEGIN; INSERT INTO dpop_replay (tenant_id, key_hash, expires_at) VALUES ('00000000-0000-4000-8000-0000000000a1', '\x' || repeat('ab', 32), now() + INTERVAL '1 minute'); ROLLBACK
# the same proof again
pk_dpop_replay | BEGIN; INSERT INTO dpop_replay (tenant_id, key_hash, expires_at) VALUES ('00000000-0000-4000-8000-0000000000a1', '\x' || repeat('ab', 32), now() + INTERVAL '1 minute'); INSERT INTO dpop_replay (tenant_id, key_hash, expires_at) VALUES ('00000000-0000-4000-8000-0000000000a1', '\x' || repeat('ab', 32), now() + INTERVAL '1 minute'); ROLLBACK
# a hash that is not SHA-256
ck_dpop_replay_key_hash | BEGIN; INSERT INTO dpop_replay (tenant_id, key_hash, expires_at) VALUES ('00000000-0000-4000-8000-0000000000a1', '\xab', now() + INTERVAL '1 minute'); ROLLBACK
