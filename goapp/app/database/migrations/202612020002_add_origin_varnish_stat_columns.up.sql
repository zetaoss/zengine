-- Persist origin rejections (403/429), Varnish load shedding and Varnish cache hit/miss
-- counts collected by the Kubernetes statistics tasks. The K8s tables are created lazily
-- by the tasks, so leave environments where they do not exist yet unchanged; AutoMigrate
-- will create them with these columns when collection starts.

SET @stat_k8s_hourly_origin_rejected_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'origin_rejected'
);
SET @stat_k8s_hourly_origin_rejected_sql := IF(
  @stat_k8s_hourly_origin_rejected_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `origin_rejected` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_origin_rejected_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_hourly_origin_shed_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'origin_shed'
);
SET @stat_k8s_hourly_origin_shed_sql := IF(
  @stat_k8s_hourly_origin_shed_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `origin_shed` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_origin_shed_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_hourly_cache_hits_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'cache_hits'
);
SET @stat_k8s_hourly_cache_hits_sql := IF(
  @stat_k8s_hourly_cache_hits_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `cache_hits` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_cache_hits_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_hourly_cache_misses_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'cache_misses'
);
SET @stat_k8s_hourly_cache_misses_sql := IF(
  @stat_k8s_hourly_cache_misses_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `cache_misses` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_cache_misses_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_origin_rejected_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'origin_rejected'
);
SET @stat_k8s_daily_origin_rejected_sql := IF(
  @stat_k8s_daily_origin_rejected_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `origin_rejected` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_origin_rejected_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_origin_shed_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'origin_shed'
);
SET @stat_k8s_daily_origin_shed_sql := IF(
  @stat_k8s_daily_origin_shed_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `origin_shed` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_origin_shed_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_cache_hits_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'cache_hits'
);
SET @stat_k8s_daily_cache_hits_sql := IF(
  @stat_k8s_daily_cache_hits_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `cache_hits` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_cache_hits_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_cache_misses_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'cache_misses'
);
SET @stat_k8s_daily_cache_misses_sql := IF(
  @stat_k8s_daily_cache_misses_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `cache_misses` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_cache_misses_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_origin_rejected_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'origin_rejected'
);
SET @stat_k8s_10m_origin_rejected_sql := IF(
  @stat_k8s_10m_origin_rejected_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `origin_rejected` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_origin_rejected_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_origin_shed_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'origin_shed'
);
SET @stat_k8s_10m_origin_shed_sql := IF(
  @stat_k8s_10m_origin_shed_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `origin_shed` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_origin_shed_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_cache_hits_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'cache_hits'
);
SET @stat_k8s_10m_cache_hits_sql := IF(
  @stat_k8s_10m_cache_hits_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `cache_hits` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_cache_hits_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_cache_misses_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'cache_misses'
);
SET @stat_k8s_10m_cache_misses_sql := IF(
  @stat_k8s_10m_cache_misses_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `cache_misses` DOUBLE NOT NULL DEFAULT 0',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_cache_misses_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
