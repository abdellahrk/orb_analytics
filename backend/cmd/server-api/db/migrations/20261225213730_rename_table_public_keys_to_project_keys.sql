-- migrate:up
ALTER TABLE public_keys RENAME TO project_keys;

-- migrate:down
