-- The shop has no courier of its own, so paying one in cash or by card was
-- never a thing it could offer. Payment is a Kaspi transfer to the company
-- account, a bank transfer, or a wallet — Google Pay and Apple Pay.
--
-- The two courier methods stay in the constraint even though the API stops
-- accepting them: orders already placed carry those values, and an order is a
-- record of what was agreed, not something to rewrite because the shop changed
-- how it takes money. Which methods a customer may pick now is enforced where
-- new orders arrive, not here.
ALTER TABLE orders DROP CONSTRAINT orders_payment_method_check;

ALTER TABLE orders ADD CONSTRAINT orders_payment_method_check
    CHECK (payment_method IN (
        'kaspi', 'bank_transfer', 'google_pay', 'apple_pay',
        -- Historical, no longer offered.
        'cash', 'card_on_delivery'
    ));
