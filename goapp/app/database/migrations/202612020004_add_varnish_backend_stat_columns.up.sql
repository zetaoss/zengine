-- Persist Varnish backend request, error and p95 latency metrics and anonymous backend
-- requests collected by the Kubernetes statistics tasks. The K8s tables are created lazily
-- by the tasks, so leave environments where they do not exist yet unchanged; AutoMigrate
-- will create them with these columns when collection starts.

SET @stat_k8s_hourly_backend_requests_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'backend_requests'
);
SET @stat_k8s_hourly_backend_requests_sql := IF(
  @stat_k8s_hourly_backend_requests_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `backend_requests` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_backend_requests_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_hourly_backend_errors_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'backend_errors'
);
SET @stat_k8s_hourly_backend_errors_sql := IF(
  @stat_k8s_hourly_backend_errors_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `backend_errors` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_backend_errors_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_hourly_backend_p95_ms_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'backend_p95_ms'
);
SET @stat_k8s_hourly_backend_p95_ms_sql := IF(
  @stat_k8s_hourly_backend_p95_ms_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `backend_p95_ms` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_backend_p95_ms_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_hourly_anon_requests_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'anon_requests'
);
SET @stat_k8s_hourly_anon_requests_sql := IF(
  @stat_k8s_hourly_anon_requests_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `anon_requests` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_anon_requests_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_backend_requests_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'backend_requests'
);
SET @stat_k8s_daily_backend_requests_sql := IF(
  @stat_k8s_daily_backend_requests_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `backend_requests` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_backend_requests_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_backend_errors_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'backend_errors'
);
SET @stat_k8s_daily_backend_errors_sql := IF(
  @stat_k8s_daily_backend_errors_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `backend_errors` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_backend_errors_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_backend_p95_ms_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'backend_p95_ms'
);
SET @stat_k8s_daily_backend_p95_ms_sql := IF(
  @stat_k8s_daily_backend_p95_ms_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `backend_p95_ms` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_backend_p95_ms_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_anon_requests_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'anon_requests'
);
SET @stat_k8s_daily_anon_requests_sql := IF(
  @stat_k8s_daily_anon_requests_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `anon_requests` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_anon_requests_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_backend_requests_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'backend_requests'
);
SET @stat_k8s_10m_backend_requests_sql := IF(
  @stat_k8s_10m_backend_requests_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `backend_requests` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_backend_requests_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_backend_errors_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'backend_errors'
);
SET @stat_k8s_10m_backend_errors_sql := IF(
  @stat_k8s_10m_backend_errors_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `backend_errors` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_backend_errors_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_backend_p95_ms_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'backend_p95_ms'
);
SET @stat_k8s_10m_backend_p95_ms_sql := IF(
  @stat_k8s_10m_backend_p95_ms_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `backend_p95_ms` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_backend_p95_ms_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_anon_requests_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'anon_requests'
);
SET @stat_k8s_10m_anon_requests_sql := IF(
  @stat_k8s_10m_anon_requests_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `anon_requests` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_anon_requests_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
