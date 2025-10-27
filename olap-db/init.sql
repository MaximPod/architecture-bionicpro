CREATE TABLE IF NOT EXISTS reports_data (
    id UInt32,
    user_id UInt32,
    name String,
    email String,
    age UInt32,
    gender String,
    country String,
    address String,
    phone String,
    prosthesis_type String,
    muscle_group String,
    signal_frequency UInt32,
    signal_duration UInt32,
    signal_amplitude Decimal(5,2),
    signal_time DateTime
) ENGINE = MergeTree()

ORDER BY (user_id, prosthesis_type, signal_time);

INSERT INTO reports_data
SELECT *
FROM file('data.csv', 'CSV');
