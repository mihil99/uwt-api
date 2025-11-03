ALTER TABLE users
ADD auth_type auth_type NOT NULL DEFAULT 'BASIC'

---- create above / drop below ----

ALTER TABLE users
DROP auth_type
