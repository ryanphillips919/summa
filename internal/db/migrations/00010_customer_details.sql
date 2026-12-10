-- +goose Up
ALTER TABLE customers ADD COLUMN phone TEXT;
ALTER TABLE customers ADD COLUMN contact_person TEXT;
ALTER TABLE customers ADD COLUMN notes TEXT;

-- +goose Down
ALTER TABLE customers DROP COLUMN notes;
ALTER TABLE customers DROP COLUMN contact_person;
ALTER TABLE customers DROP COLUMN phone;
