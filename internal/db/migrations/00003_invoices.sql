-- +goose Up
-- SQLite requires a unique key on the columns referenced by a composite foreign key.
CREATE UNIQUE INDEX customers_organization_id_id ON customers (organization_id, id);

CREATE TABLE invoices (
  id                    INTEGER PRIMARY KEY,
  organization_id       INTEGER NOT NULL REFERENCES organizations(id),
  customer_id           INTEGER NOT NULL,
  number                TEXT NOT NULL,
  issue_date            TEXT NOT NULL,
  due_date              TEXT NOT NULL,
  posted_transaction_id INTEGER REFERENCES transactions(id),
  UNIQUE (organization_id, number),
  FOREIGN KEY (organization_id, customer_id) REFERENCES customers(organization_id, id)
);

CREATE UNIQUE INDEX invoices_posted_transaction_id_unique ON invoices (posted_transaction_id);

-- Quantities are whole units and prices are cents; totals are calculated from lines.
CREATE TABLE invoice_lines (
  id               INTEGER PRIMARY KEY,
  invoice_id       INTEGER NOT NULL REFERENCES invoices(id),
  description      TEXT NOT NULL,
  quantity         INTEGER NOT NULL CHECK (quantity > 0),
  unit_price_cents INTEGER NOT NULL CHECK (unit_price_cents >= 0),
  -- Keep quantity times price within SQLite's signed 64-bit integer range.
  CHECK (unit_price_cents = 0 OR quantity <= 9223372036854775807 / unit_price_cents)
);

-- +goose StatementBegin
CREATE TRIGGER protect_posted_invoice_update BEFORE UPDATE ON invoices
WHEN OLD.posted_transaction_id IS NOT NULL
BEGIN
  SELECT RAISE(ABORT, 'posted invoice cannot be changed');
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER protect_posted_invoice_delete BEFORE DELETE ON invoices
WHEN OLD.posted_transaction_id IS NOT NULL
BEGIN
  SELECT RAISE(ABORT, 'posted invoice cannot be deleted');
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER protect_posted_invoice_line_insert BEFORE INSERT ON invoice_lines
WHEN EXISTS (SELECT 1 FROM invoices WHERE id = NEW.invoice_id AND posted_transaction_id IS NOT NULL)
BEGIN
  SELECT RAISE(ABORT, 'posted invoice lines cannot be changed');
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER protect_posted_invoice_line_update BEFORE UPDATE ON invoice_lines
WHEN EXISTS (SELECT 1 FROM invoices WHERE id IN (OLD.invoice_id, NEW.invoice_id) AND posted_transaction_id IS NOT NULL)
BEGIN
  SELECT RAISE(ABORT, 'posted invoice lines cannot be changed');
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER protect_posted_invoice_line_delete BEFORE DELETE ON invoice_lines
WHEN EXISTS (SELECT 1 FROM invoices WHERE id = OLD.invoice_id AND posted_transaction_id IS NOT NULL)
BEGIN
  SELECT RAISE(ABORT, 'posted invoice lines cannot be changed');
END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER protect_posted_invoice_line_delete;
DROP TRIGGER protect_posted_invoice_line_update;
DROP TRIGGER protect_posted_invoice_line_insert;
DROP TRIGGER protect_posted_invoice_delete;
DROP TRIGGER protect_posted_invoice_update;
DROP TABLE invoice_lines;
DROP TABLE invoices;
DROP INDEX customers_organization_id_id;
