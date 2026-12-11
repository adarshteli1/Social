CREATE TABLE IF NOT EXISTS roles(
    id BIGSERIAL PRIMARY KEY,
    name varchar(255) NOT NULL UNIQUE,
    level INT NOT NULL DEFAULT 0,
    description TEXT
);
INSERT INTO 
    roles(name,description,level)
VALUES
(
    'user',
    'A user can Create posts',
    1
),
(
    'moderator',
    'A moderator can update other users posts',
    2
),
(
    'admin',
    'A admin can update and delete other users posts',
    3
);
