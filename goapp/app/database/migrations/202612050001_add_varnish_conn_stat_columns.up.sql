-- Persist the prod3 Varnish backend connection peaks (anon, search_crawler) and the search crawler
-- requests and load shed collected by the Kubernetes statistics tasks. NULL means not collected,
-- so slots from before this change are not drawn as 0. The K8s tables are created lazily by the
-- tasks, so leave environments where they do not exist yet unchanged; AutoMigrate will create
-- them with these columns when collection starts.

SET @stat_k8s_hourly_anon_conn_peak_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'anon_conn_peak'
);
SET @stat_k8s_hourly_anon_conn_peak_sql := IF(
  @stat_k8s_hourly_anon_conn_peak_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `anon_conn_peak` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_anon_conn_peak_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_hourly_crawler_conn_peak_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'crawler_conn_peak'
);
SET @stat_k8s_hourly_crawler_conn_peak_sql := IF(
  @stat_k8s_hourly_crawler_conn_peak_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `crawler_conn_peak` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_crawler_conn_peak_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_hourly_crawler_requests_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'crawler_requests'
);
SET @stat_k8s_hourly_crawler_requests_sql := IF(
  @stat_k8s_hourly_crawler_requests_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `crawler_requests` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_crawler_requests_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_hourly_crawler_shed_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'crawler_shed'
);
SET @stat_k8s_hourly_crawler_shed_sql := IF(
  @stat_k8s_hourly_crawler_shed_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `crawler_shed` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_crawler_shed_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_anon_conn_peak_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'anon_conn_peak'
);
SET @stat_k8s_10m_anon_conn_peak_sql := IF(
  @stat_k8s_10m_anon_conn_peak_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `anon_conn_peak` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_anon_conn_peak_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_crawler_conn_peak_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'crawler_conn_peak'
);
SET @stat_k8s_10m_crawler_conn_peak_sql := IF(
  @stat_k8s_10m_crawler_conn_peak_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `crawler_conn_peak` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_crawler_conn_peak_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_crawler_requests_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'crawler_requests'
);
SET @stat_k8s_10m_crawler_requests_sql := IF(
  @stat_k8s_10m_crawler_requests_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `crawler_requests` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_crawler_requests_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_crawler_shed_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'crawler_shed'
);
SET @stat_k8s_10m_crawler_shed_sql := IF(
  @stat_k8s_10m_crawler_shed_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `crawler_shed` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_crawler_shed_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_anon_conn_peak_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'anon_conn_peak'
);
SET @stat_k8s_daily_anon_conn_peak_sql := IF(
  @stat_k8s_daily_anon_conn_peak_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `anon_conn_peak` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_anon_conn_peak_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_crawler_conn_peak_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'crawler_conn_peak'
);
SET @stat_k8s_daily_crawler_conn_peak_sql := IF(
  @stat_k8s_daily_crawler_conn_peak_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `crawler_conn_peak` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_crawler_conn_peak_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_crawler_requests_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'crawler_requests'
);
SET @stat_k8s_daily_crawler_requests_sql := IF(
  @stat_k8s_daily_crawler_requests_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `crawler_requests` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_crawler_requests_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_crawler_shed_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'crawler_shed'
);
SET @stat_k8s_daily_crawler_shed_sql := IF(
  @stat_k8s_daily_crawler_shed_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `crawler_shed` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_crawler_shed_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
