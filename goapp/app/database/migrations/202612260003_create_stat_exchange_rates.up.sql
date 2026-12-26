CREATE TABLE IF NOT EXISTS stat_exchange_rates (
  month CHAR(7) NOT NULL,
  usd_krw DECIMAL(10,2) NOT NULL,
  PRIMARY KEY (month)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
