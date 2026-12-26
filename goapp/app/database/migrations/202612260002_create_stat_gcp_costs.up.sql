CREATE TABLE IF NOT EXISTS stat_gcp_costs (
  month CHAR(7) NOT NULL,
  currency CHAR(3) NOT NULL,
  cost DECIMAL(14,2) NOT NULL,
  PRIMARY KEY (month, currency)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
