-- migrate:up
SELECT create_hypertable(
    'events',
    by_range('time'),
    if_not_exists => TRUE
);

-- migrate:down
