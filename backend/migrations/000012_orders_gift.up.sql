-- A checkout can mark an order as a gift: flowers go to the recipient rather
-- than the buyer. Recipient fields are empty strings when is_gift is false so
-- the rows read uniformly without NULL handling everywhere they are scanned.
ALTER TABLE orders
    ADD COLUMN is_gift        boolean NOT NULL DEFAULT false,
    ADD COLUMN recipient_name text    NOT NULL DEFAULT '',
    ADD COLUMN recipient_phone text   NOT NULL DEFAULT '';