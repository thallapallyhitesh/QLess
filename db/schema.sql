
-- creating admin table with id , name , email , password

CREATE TABLE admins(
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(100) NOT NULL
);

-- CREATING QUEUE TABLE WITH ID , NAME , CURRENT_TOKEN , AVERAGE_WAIT_MIN , STATUS

CREATE TABLE queues (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    current_token INT DEFAULT 0,
    average_wait_min INT DEFAULT 5,
    status VARCHAR(20) NOT NULL DEFAULT 'OPEN'
);

--- CREATING TOKENS TABLE WITH ID , QUEUE_ID , TOKEN_NUMBER , STATUS

CREATE TABLE tokens(
    id SERIAL PRIMARY KEY,
    queue_id INT NOT NULL,
    token_number INT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'WAITING',

    CONSTRAINT fk_queue
        FOREIGN KEY (queue_id)
        REFERENCES queues(id)
        ON DELETE CASCADE
);

