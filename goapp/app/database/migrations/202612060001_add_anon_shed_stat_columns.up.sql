-- Persist the Varnish requests and load shed of the anon backend alone, so the anon shed
-- ratio no longer mixes in the search_crawler backend. NULL means not collected. Tables missing
-- in an environment are left to AutoMigrate.

SET @stat_k8s_hourly_anon_backend_requests_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'anon_backend_requests'
);
SET @stat_k8s_hourly_anon_backend_requests_sql := IF(
  @stat_k8s_hourly_anon_backend_requests_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `anon_backend_requests` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_anon_backend_requests_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_hourly_anon_shed_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'anon_shed'
);
SET @stat_k8s_hourly_anon_shed_sql := IF(
  @stat_k8s_hourly_anon_shed_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `anon_shed` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_anon_shed_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_anon_backend_requests_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'anon_backend_requests'
);
SET @stat_k8s_10m_anon_backend_requests_sql := IF(
  @stat_k8s_10m_anon_backend_requests_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `anon_backend_requests` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_anon_backend_requests_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_anon_shed_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'anon_shed'
);
SET @stat_k8s_10m_anon_shed_sql := IF(
  @stat_k8s_10m_anon_shed_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `anon_shed` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_anon_shed_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_anon_backend_requests_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'anon_backend_requests'
);
SET @stat_k8s_daily_anon_backend_requests_sql := IF(
  @stat_k8s_daily_anon_backend_requests_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `anon_backend_requests` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_anon_backend_requests_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_anon_shed_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'anon_shed'
);
SET @stat_k8s_daily_anon_shed_sql := IF(
  @stat_k8s_daily_anon_shed_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `anon_shed` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_anon_shed_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
