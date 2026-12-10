-- Record actual CNY price paid when a dedicated account is purchased (exclusive access),
-- so upgrading from exclusive access to full buyout deducts the already-paid amount.

ALTER TABLE accounts
    ADD COLUMN IF NOT EXISTS sold_price NUMERIC(20,2) NOT NULL DEFAULT 0;
