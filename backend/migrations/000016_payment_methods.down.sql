-- Restores the original set of payment methods.
--
-- Orders taken through a wallet have no equivalent in that set, and the
-- narrower constraint cannot be restored while they exist. They are re-labelled
-- as 'kaspi', which is the closest surviving truth — the money arrived in the
-- same account — and is the only thing that keeps the rollback runnable.
UPDATE orders
SET payment_method = 'kaspi'
WHERE payment_method IN ('google_pay', 'apple_pay');

ALTER TABLE orders DROP CONSTRAINT orders_payment_method_check;

ALTER TABLE orders ADD CONSTRAINT orders_payment_method_check
    CHECK (payment_method IN ('cash', 'card_on_delivery', 'kaspi', 'bank_transfer'));
