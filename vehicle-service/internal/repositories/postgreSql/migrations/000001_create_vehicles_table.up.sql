CREATE TABLE vehicles (
  id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  driver_id INT NOT NULL,
  description VARCHAR(255) NOT NULL,
  capacity INT NOT NULL CHECK (capacity BETWEEN 1 AND 5),
  fabrication_year INT NOT NULL CHECK (fabrication_year BETWEEN 1900 AND 2100),
  market_value NUMERIC(10,2) NOT NULL
);

