ALTER TABLE users
ADD email TEXT NULL DEFAULT NULL;

ALTER TABLE users
ADD password_hash TEXT NULL DEFAULT NULL;
---- create above / drop below ----

ALTER TABLE users
DROP password_hash;

ALTER TABLE users
DROP email;
