CREATE TABLE trips (
    id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    origin TEXT NOT NULL,
    destination TEXT NOT NULL,
    vehicle_id INT NOT NULL,
    trip_date DATE NOT NULL,
    total_cost NUMERIC(10,2) NOT NULL,
    state TEXT NOT NULL
);

CREATE TABLE trip_passengers (
    trip_id INT REFERENCES trips(id) ON DELETE CASCADE,
    user_id INT NOT NULL,
    PRIMARY KEY (trip_id, user_id)
);