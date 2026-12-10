-- +goose Up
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
