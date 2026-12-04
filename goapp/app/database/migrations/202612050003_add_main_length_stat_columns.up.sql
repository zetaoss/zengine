-- Count non-redirect main namespace pages, and those under 300 and 600 bytes, with the MediaWiki
-- statistics. NULL means not counted, so slots from before this change are not drawn as 0.

SET @stat_mw_hourly_main_pages_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_mw_hourly'
    AND column_name = 'main_pages'
);
SET @stat_mw_hourly_main_pages_sql := IF(
  @stat_mw_hourly_main_pages_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_mw_hourly'
  ),
  'ALTER TABLE `stat_mw_hourly` ADD COLUMN `main_pages` BIGINT UNSIGNED NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_mw_hourly_main_pages_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_mw_hourly_main_lt300_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_mw_hourly'
    AND column_name = 'main_lt300'
);
SET @stat_mw_hourly_main_lt300_sql := IF(
  @stat_mw_hourly_main_lt300_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_mw_hourly'
  ),
  'ALTER TABLE `stat_mw_hourly` ADD COLUMN `main_lt300` BIGINT UNSIGNED NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_mw_hourly_main_lt300_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_mw_hourly_main_lt600_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_mw_hourly'
    AND column_name = 'main_lt600'
);
SET @stat_mw_hourly_main_lt600_sql := IF(
  @stat_mw_hourly_main_lt600_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_mw_hourly'
  ),
  'ALTER TABLE `stat_mw_hourly` ADD COLUMN `main_lt600` BIGINT UNSIGNED NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_mw_hourly_main_lt600_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_mw_daily_main_pages_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_mw_daily'
    AND column_name = 'main_pages'
);
SET @stat_mw_daily_main_pages_sql := IF(
  @stat_mw_daily_main_pages_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_mw_daily'
  ),
  'ALTER TABLE `stat_mw_daily` ADD COLUMN `main_pages` BIGINT UNSIGNED NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_mw_daily_main_pages_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_mw_daily_main_lt300_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_mw_daily'
    AND column_name = 'main_lt300'
);
SET @stat_mw_daily_main_lt300_sql := IF(
  @stat_mw_daily_main_lt300_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_mw_daily'
  ),
  'ALTER TABLE `stat_mw_daily` ADD COLUMN `main_lt300` BIGINT UNSIGNED NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_mw_daily_main_lt300_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @stat_mw_daily_main_lt600_exists := (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'stat_mw_daily'
    AND column_name = 'main_lt600'
);
SET @stat_mw_daily_main_lt600_sql := IF(
  @stat_mw_daily_main_lt600_exists = 0
  AND EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = DATABASE() AND table_name = 'stat_mw_daily'
  ),
  'ALTER TABLE `stat_mw_daily` ADD COLUMN `main_lt600` BIGINT UNSIGNED NULL DEFAULT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @stat_mw_daily_main_lt600_sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
