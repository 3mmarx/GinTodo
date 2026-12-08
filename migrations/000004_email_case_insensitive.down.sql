-- The lowercasing of existing emails is intentionally not reverted: the
-- original casing is not recorded, and lowercase addresses remain valid.
DROP INDEX IF EXISTS users_email_lower_key;
