-- Reverses 000010_cities.
--
-- Every migration needs a working down file: it is what makes a bad
-- deploy recoverable rather than an incident.
DROP TRIGGER IF EXISTS cities_set_updated_at ON cities;
DROP TABLE IF EXISTS cities;