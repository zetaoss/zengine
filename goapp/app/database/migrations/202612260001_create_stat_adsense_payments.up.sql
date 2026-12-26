CREATE TABLE IF NOT EXISTS stat_adsense_payments (
  paid_on DATE NOT NULL,
  currency CHAR(3) NOT NULL,
  amount DECIMAL(14,2) NOT NULL,
  PRIMARY KEY (paid_on, currency)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
