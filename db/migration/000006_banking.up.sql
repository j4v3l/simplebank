ALTER TABLE users ADD COLUMN is_demo boolean NOT NULL DEFAULT false;

-- Existing balances have no declared unit. Keep them and their entries untouched
-- and out of the cent ledger until an operator has confirmed their denomination.
ALTER TABLE accounts ADD COLUMN in_cents boolean NOT NULL DEFAULT false;
ALTER TABLE accounts ALTER COLUMN in_cents SET DEFAULT true;
COMMENT ON COLUMN accounts.in_cents IS 'Only cent-denominated accounts participate in the banking API';

CREATE TABLE cards (
    id bigserial PRIMARY KEY,
    account_id bigint NOT NULL REFERENCES accounts,
    last_four varchar(4) NOT NULL CHECK (last_four ~ '^[0-9]{4}$'),
    monthly_limit bigint NOT NULL CHECK (monthly_limit > 0),
    frozen boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (account_id, last_four)
);

CREATE TABLE invoices (
    id bigserial PRIMARY KEY,
    issuer varchar NOT NULL REFERENCES users(username),
    payer varchar NOT NULL REFERENCES users(username),
    kind varchar NOT NULL CHECK (kind IN ('invoice', 'request')),
    currency varchar NOT NULL CHECK (currency IN ('USD', 'GBP', 'EUR', 'CAD')),
    amount bigint NOT NULL CHECK (amount > 0),
    description varchar NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    due_date date,
    paid_at timestamptz,
    CHECK (issuer <> payer)
);
CREATE INDEX ON invoices (issuer, created_at DESC);
CREATE INDEX ON invoices (payer, created_at DESC);

CREATE TABLE exchange_rates (
    id bigserial PRIMARY KEY,
    source varchar NOT NULL,
    published date NOT NULL,
    usd numeric NOT NULL CHECK (usd > 0),
    gbp numeric NOT NULL CHECK (gbp > 0),
    cad numeric NOT NULL CHECK (cad > 0),
    cached boolean NOT NULL DEFAULT false,
    fetched_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE bank_receipts (
    owner varchar NOT NULL REFERENCES users(username),
    request_id varchar(128) NOT NULL,
    action varchar NOT NULL,
    request jsonb NOT NULL,
    response jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (owner, request_id)
);

ALTER TABLE entries
    ADD COLUMN kind varchar NOT NULL DEFAULT 'transfer',
    ADD COLUMN description varchar NOT NULL DEFAULT '',
    ADD COLUMN category varchar NOT NULL DEFAULT 'Transfer',
    ADD COLUMN counterparty varchar NOT NULL DEFAULT '',
    ADD COLUMN card_id bigint REFERENCES cards,
    ADD COLUMN invoice_id bigint REFERENCES invoices,
    ADD COLUMN transfer_id bigint REFERENCES transfers,
    ADD COLUMN rate_id bigint REFERENCES exchange_rates;
CREATE INDEX ON entries (account_id, created_at DESC);
CREATE INDEX ON entries (card_id, created_at DESC) WHERE card_id IS NOT NULL;
CREATE UNIQUE INDEX ON entries (invoice_id, account_id) WHERE invoice_id IS NOT NULL;
