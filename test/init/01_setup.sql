CREATE EXTENSION IF NOT EXISTS pg_stat_statements;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'readonly') THEN
    CREATE ROLE readonly LOGIN PASSWORD 'readonly';
  END IF;
END $$;

GRANT CONNECT ON DATABASE postgres TO readonly;
GRANT pg_monitor TO readonly;
GRANT pg_read_all_stats TO readonly;
