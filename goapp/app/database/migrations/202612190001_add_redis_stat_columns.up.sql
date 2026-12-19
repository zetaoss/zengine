-- Persist Redis memory, eviction, and cache hit/miss metrics from bob/redis_exporter.
-- NULL means not collected. Tables missing in an environment are left to AutoMigrate.

SET @stat_k8s_hourly_redis_persist_memory_used_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'redis_persist_memory_used'
);
SET @stat_k8s_hourly_redis_persist_memory_used_sql := IF(
  @stat_k8s_hourly_redis_persist_memory_used_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `redis_persist_memory_used` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_redis_persist_memory_used_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_hourly_redis_persist_memory_max_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'redis_persist_memory_max'
);
SET @stat_k8s_hourly_redis_persist_memory_max_sql := IF(
  @stat_k8s_hourly_redis_persist_memory_max_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `redis_persist_memory_max` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_redis_persist_memory_max_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_hourly_redis_volatile_memory_used_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'redis_volatile_memory_used'
);
SET @stat_k8s_hourly_redis_volatile_memory_used_sql := IF(
  @stat_k8s_hourly_redis_volatile_memory_used_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `redis_volatile_memory_used` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_redis_volatile_memory_used_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_hourly_redis_volatile_memory_max_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'redis_volatile_memory_max'
);
SET @stat_k8s_hourly_redis_volatile_memory_max_sql := IF(
  @stat_k8s_hourly_redis_volatile_memory_max_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `redis_volatile_memory_max` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_redis_volatile_memory_max_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_hourly_redis_volatile_evicted_keys_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'redis_volatile_evicted_keys'
);
SET @stat_k8s_hourly_redis_volatile_evicted_keys_sql := IF(
  @stat_k8s_hourly_redis_volatile_evicted_keys_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `redis_volatile_evicted_keys` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_redis_volatile_evicted_keys_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_hourly_redis_volatile_hits_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'redis_volatile_hits'
);
SET @stat_k8s_hourly_redis_volatile_hits_sql := IF(
  @stat_k8s_hourly_redis_volatile_hits_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `redis_volatile_hits` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_redis_volatile_hits_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_hourly_redis_volatile_misses_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_hourly'
    AND column_name = 'redis_volatile_misses'
);
SET @stat_k8s_hourly_redis_volatile_misses_sql := IF(
  @stat_k8s_hourly_redis_volatile_misses_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_hourly'
  ),
  'ALTER TABLE `stat_k8s_hourly` ADD COLUMN `redis_volatile_misses` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_hourly_redis_volatile_misses_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_redis_persist_memory_used_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'redis_persist_memory_used'
);
SET @stat_k8s_daily_redis_persist_memory_used_sql := IF(
  @stat_k8s_daily_redis_persist_memory_used_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `redis_persist_memory_used` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_redis_persist_memory_used_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_redis_persist_memory_max_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'redis_persist_memory_max'
);
SET @stat_k8s_daily_redis_persist_memory_max_sql := IF(
  @stat_k8s_daily_redis_persist_memory_max_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `redis_persist_memory_max` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_redis_persist_memory_max_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_redis_volatile_memory_used_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'redis_volatile_memory_used'
);
SET @stat_k8s_daily_redis_volatile_memory_used_sql := IF(
  @stat_k8s_daily_redis_volatile_memory_used_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `redis_volatile_memory_used` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_redis_volatile_memory_used_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_redis_volatile_memory_max_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'redis_volatile_memory_max'
);
SET @stat_k8s_daily_redis_volatile_memory_max_sql := IF(
  @stat_k8s_daily_redis_volatile_memory_max_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `redis_volatile_memory_max` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_redis_volatile_memory_max_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_redis_volatile_evicted_keys_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'redis_volatile_evicted_keys'
);
SET @stat_k8s_daily_redis_volatile_evicted_keys_sql := IF(
  @stat_k8s_daily_redis_volatile_evicted_keys_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `redis_volatile_evicted_keys` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_redis_volatile_evicted_keys_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_redis_volatile_hits_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'redis_volatile_hits'
);
SET @stat_k8s_daily_redis_volatile_hits_sql := IF(
  @stat_k8s_daily_redis_volatile_hits_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `redis_volatile_hits` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_redis_volatile_hits_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_daily_redis_volatile_misses_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_daily'
    AND column_name = 'redis_volatile_misses'
);
SET @stat_k8s_daily_redis_volatile_misses_sql := IF(
  @stat_k8s_daily_redis_volatile_misses_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_daily'
  ),
  'ALTER TABLE `stat_k8s_daily` ADD COLUMN `redis_volatile_misses` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_daily_redis_volatile_misses_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_redis_persist_memory_used_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'redis_persist_memory_used'
);
SET @stat_k8s_10m_redis_persist_memory_used_sql := IF(
  @stat_k8s_10m_redis_persist_memory_used_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `redis_persist_memory_used` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_redis_persist_memory_used_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_redis_persist_memory_max_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'redis_persist_memory_max'
);
SET @stat_k8s_10m_redis_persist_memory_max_sql := IF(
  @stat_k8s_10m_redis_persist_memory_max_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `redis_persist_memory_max` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_redis_persist_memory_max_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_redis_volatile_memory_used_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'redis_volatile_memory_used'
);
SET @stat_k8s_10m_redis_volatile_memory_used_sql := IF(
  @stat_k8s_10m_redis_volatile_memory_used_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `redis_volatile_memory_used` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_redis_volatile_memory_used_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_redis_volatile_memory_max_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'redis_volatile_memory_max'
);
SET @stat_k8s_10m_redis_volatile_memory_max_sql := IF(
  @stat_k8s_10m_redis_volatile_memory_max_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `redis_volatile_memory_max` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_redis_volatile_memory_max_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_redis_volatile_evicted_keys_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'redis_volatile_evicted_keys'
);
SET @stat_k8s_10m_redis_volatile_evicted_keys_sql := IF(
  @stat_k8s_10m_redis_volatile_evicted_keys_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `redis_volatile_evicted_keys` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_redis_volatile_evicted_keys_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_redis_volatile_hits_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'redis_volatile_hits'
);
SET @stat_k8s_10m_redis_volatile_hits_sql := IF(
  @stat_k8s_10m_redis_volatile_hits_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `redis_volatile_hits` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_redis_volatile_hits_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_k8s_10m_redis_volatile_misses_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_k8s_10m'
    AND column_name = 'redis_volatile_misses'
);
SET @stat_k8s_10m_redis_volatile_misses_sql := IF(
  @stat_k8s_10m_redis_volatile_misses_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_k8s_10m'
  ),
  'ALTER TABLE `stat_k8s_10m` ADD COLUMN `redis_volatile_misses` DOUBLE NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_k8s_10m_redis_volatile_misses_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
