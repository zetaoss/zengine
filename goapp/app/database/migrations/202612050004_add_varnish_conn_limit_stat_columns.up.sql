-- Persist the prod3 Varnish backend connection limits (anon, search_crawler) that
-- varnish-config-exporter reads from the VCL, so the peaks can be compared with the limit of
-- their time. NULL means not collected. Tables missing in an environment are left to AutoMigrate.

SET @stat_k8s_hourly_anon_conn_limit_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'anon_conn_limit'
);
SET @stat_k8s_hourly_anon_conn_limit_sql := IF(
  @stat_k8s_hourly_anon_conn_limit_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `anon_conn_limit` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_anon_conn_limit_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_hourly_crawler_conn_limit_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'crawler_conn_limit'
);
SET @stat_k8s_hourly_crawler_conn_limit_sql := IF(
  @stat_k8s_hourly_crawler_conn_limit_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `crawler_conn_limit` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_crawler_conn_limit_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_anon_conn_limit_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'anon_conn_limit'
);
SET @stat_k8s_10m_anon_conn_limit_sql := IF(
  @stat_k8s_10m_anon_conn_limit_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `anon_conn_limit` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_anon_conn_limit_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_crawler_conn_limit_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'crawler_conn_limit'
);
SET @stat_k8s_10m_crawler_conn_limit_sql := IF(
  @stat_k8s_10m_crawler_conn_limit_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `crawler_conn_limit` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_crawler_conn_limit_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_anon_conn_limit_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'anon_conn_limit'
);
SET @stat_k8s_daily_anon_conn_limit_sql := IF(
  @stat_k8s_daily_anon_conn_limit_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `anon_conn_limit` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_anon_conn_limit_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_crawler_conn_limit_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'crawler_conn_limit'
);
SET @stat_k8s_daily_crawler_conn_limit_sql := IF(
  @stat_k8s_daily_crawler_conn_limit_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `crawler_conn_limit` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_crawler_conn_limit_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
