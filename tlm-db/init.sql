CREATE TABLE IF NOT EXISTS emg_sensor_data (
    user_id SERIAL PRIMARY KEY,
    prosthesis_type VARCHAR(100),
    muscle_group VARCHAR(100),
    signal_frequency NUMERIC,
    signal_duration NUMERIC,
    signal_amplitude REAL,
    signal_time TIMESTAMP
 
);

COPY emg_sensor_data(user_id,prosthesis_type,muscle_group,signal_frequency,signal_duration,signal_amplitude,signal_time)
FROM '/docker-entrypoint-initdb.d/tlm.csv'
DELIMITER ','
CSV HEADER;
