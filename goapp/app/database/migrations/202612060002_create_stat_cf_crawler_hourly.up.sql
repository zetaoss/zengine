CREATE TABLE IF NOT EXISTS stat_cf_crawler_hourly (
  timeslot DATETIME NOT NULL,
  bot VARCHAR(16) NOT NULL,
  status SMALLINT NOT NULL,
  requests BIGINT NOT NULL DEFAULT 0,
  PRIMARY KEY (timeslot, bot, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
