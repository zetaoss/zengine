CREATE TABLE IF NOT EXISTS stat_cf_monthly (
  timeslot DATE NOT NULL,
  uniq_uniques BIGINT UNSIGNED NOT NULL,
  through_date DATE NOT NULL,
  fetched_at DATETIME NOT NULL,
  PRIMARY KEY (timeslot)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS stat_ga_monthly (
  timeslot DATE NOT NULL,
  active_users BIGINT UNSIGNED NOT NULL,
  sessions BIGINT UNSIGNED NOT NULL,
  screen_page_views BIGINT UNSIGNED NOT NULL,
  through_date DATE NOT NULL,
  fetched_at DATETIME NOT NULL,
  PRIMARY KEY (timeslot)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
