ALTER TABLE entries
    DROP COLUMN kind,
    DROP COLUMN description,
    DROP COLUMN category,
    DROP COLUMN counterparty,
    DROP COLUMN card_id,
    DROP COLUMN invoice_id,
    DROP COLUMN transfer_id,
    DROP COLUMN rate_id;
DROP INDEX entries_account_id_created_at_idx;
DROP TABLE bank_receipts, exchange_rates, invoices, cards;
ALTER TABLE accounts DROP COLUMN in_cents;
ALTER TABLE users DROP COLUMN is_demo;
