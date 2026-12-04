CREATE TABLE IF NOT EXISTS stat_gsc_inspections (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  day DATE NOT NULL,
  inspected_at DATETIME NOT NULL,
  page_id BIGINT NOT NULL,
  title VARCHAR(255) NOT NULL,
  url VARCHAR(1024) NOT NULL,
  verdict VARCHAR(32) NOT NULL DEFAULT '',
  coverage_state VARCHAR(128) NOT NULL DEFAULT '',
  indexing_state VARCHAR(64) NOT NULL DEFAULT '',
  page_fetch_state VARCHAR(64) NOT NULL DEFAULT '',
  robots_txt_state VARCHAR(32) NOT NULL DEFAULT '',
  last_crawl_time DATETIME NULL DEFAULT NULL,
  google_canonical VARCHAR(1024) NOT NULL DEFAULT '',
  PRIMARY KEY (id),
  KEY idx_stat_gsc_inspections_day (day),
  KEY idx_stat_gsc_inspections_page_id (page_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS stat_gsc_sitemap_daily (
  timeslot DATE NOT NULL,
  sitemaps INT NOT NULL DEFAULT 0,
  submitted BIGINT NOT NULL DEFAULT 0,
  errors BIGINT NOT NULL DEFAULT 0,
  warnings BIGINT NOT NULL DEFAULT 0,
  pending INT NOT NULL DEFAULT 0,
  last_downloaded DATETIME NULL DEFAULT NULL,
  PRIMARY KEY (timeslot)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
