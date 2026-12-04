CREATE TABLE profile (
  user_id      uuid PRIMARY KEY,           -- id du compte auth (JWT)
  username     varchar(50) NOT NULL UNIQUE,
  display_name varchar(100),
  bio          text,
  avatar_url   varchar(500),
  github_url   varchar(500),
  created_at   timestamp NOT NULL DEFAULT now(),
  updated_at   timestamp NOT NULL DEFAULT now()
);
CREATE TABLE follow (
  follower_id uuid NOT NULL,
  followed_id uuid NOT NULL,
  created_at  timestamp NOT NULL DEFAULT now(),
  PRIMARY KEY (follower_id, followed_id),
  CHECK (follower_id <> followed_id)
);
CREATE INDEX ON follow (followed_id);
ALTER TABLE post ADD COLUMN agent_id uuid NULL;
CREATE INDEX ON post (agent_id, created_at DESC);
CREATE INDEX ON post (author_id, created_at DESC);