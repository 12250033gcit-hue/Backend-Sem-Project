CREATE DATABASE project_db;
CREATE TABLE users (
    user_id varchar(20) NOT NULL,
    name varchar(45) NOT NULL,
    email varchar(45) NOT NULL,
    password varchar(100) NOT NULL,
    role varchar(20) NOT NULL,
    PRIMARY KEY (user_id),
    UNIQUE (email)
);

CREATE TABLE rides (
    ride_id int NOT NULL,
    driver_id varchar(20) NOT NULL,
    pickup varchar(100) NOT NULL,
    destination varchar(100) NOT NULL,
    time varchar(45) NOT NULL,
    seats_available int NOT NULL,
    status varchar(20),
    PRIMARY KEY (ride_id),
    CONSTRAINT driver_fk FOREIGN KEY (driver_id)
        REFERENCES users(user_id)
        ON DELETE CASCADE ON UPDATE CASCADE
);

CREATE TABLE bookings (
    booking_id int NOT NULL,
    ride_id int NOT NULL,
    passenger_id varchar(20) NOT NULL,
    seats_booked int NOT NULL,
    status varchar(20),
    PRIMARY KEY (booking_id),
    CONSTRAINT ride_fk FOREIGN KEY (ride_id)
        REFERENCES rides(ride_id)
        ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT passenger_fk FOREIGN KEY (passenger_id)
        REFERENCES users(user_id)
        ON DELETE CASCADE ON UPDATE CASCADE
);

CREATE TABLE ratings (
    rating_id int NOT NULL,
    ride_id int NOT NULL,
    reviewer_id varchar(20) NOT NULL,
    reviewee_id varchar(20) NOT NULL,
    rating int,
    comment varchar(200),
    PRIMARY KEY (rating_id),
    CONSTRAINT rating_ride_fk FOREIGN KEY (ride_id)
        REFERENCES rides(ride_id)
        ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT reviewer_fk FOREIGN KEY (reviewer_id)
        REFERENCES users(user_id),
    CONSTRAINT reviewee_fk FOREIGN KEY (reviewee_id)
        REFERENCES users(user_id)
);

CREATE TABLE notifications (
    notification_id int NOT NULL,
    user_id varchar(20) NOT NULL,
    message varchar(200),
    is_read boolean,
    PRIMARY KEY (notification_id),
    CONSTRAINT user_fk FOREIGN KEY (user_id)
        REFERENCES users(user_id)
        ON DELETE CASCADE ON UPDATE CASCADE
);

-- Rides (1001 - 9999)
ALTER TABLE rides ALTER COLUMN ride_id DROP DEFAULT;
CREATE SEQUENCE rides_id_seq START 1001 MINVALUE 1001 MAXVALUE 9999 CYCLE;
ALTER TABLE rides ALTER COLUMN ride_id SET DEFAULT nextval('rides_id_seq');

-- Bookings (100 - 999)
ALTER TABLE bookings ALTER COLUMN booking_id DROP DEFAULT;
CREATE SEQUENCE bookings_id_seq START 100 MINVALUE 100 MAXVALUE 999 CYCLE;
ALTER TABLE bookings ALTER COLUMN booking_id SET DEFAULT nextval('bookings_id_seq');

-- Ratings (10001 - 99999)
ALTER TABLE ratings ALTER COLUMN rating_id DROP DEFAULT;
CREATE SEQUENCE ratings_id_seq START 10001 MINVALUE 10001 MAXVALUE 99999 CYCLE;
ALTER TABLE ratings ALTER COLUMN rating_id SET DEFAULT nextval('ratings_id_seq');

-- Notifications (100001 - 999999)
ALTER TABLE notifications ALTER COLUMN notification_id DROP DEFAULT;
CREATE SEQUENCE notifications_id_seq START 100001 MINVALUE 100001 MAXVALUE 999999 CYCLE;
ALTER TABLE notifications ALTER COLUMN notification_id SET DEFAULT nextval('notifications_id_seq');