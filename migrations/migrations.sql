CREATE TABLE IF NOT EXISTS users (
    id SMALLINT PRIMARY KEY,
    name TEXT NOT NULL,
    is_active BOOLEAN DEFAULT true
);

CREATE TABLE IF NOT EXISTS teams (
    id SMALLINT PRIMARY KEY,
    team_name TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS team_users (
    team_id SMALLINT NOT NULL,
    user_id SMALLINT NOT NULL,
    PRIMARY KEY (team_id, user_id),
    FOREIGN KEY (team_id) REFERENCES teams(id),
    FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE TABLE IF NOT EXISTS pull_requests (
    id SMALLINT PRIMARY KEY,
    title TEXT NOT NULL,
    author TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('OPEN', 'MERGED')),
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP,
    closed_at TIMESTAMP
);

CREATE TABLE IF NOT EXISTS pull_request_reviewers (
    pull_request_id SMALLINT NOT NULL,
    reviewer_id SMALLINT NOT NULL,
    review_order SMALLINT NOT NULL,
    PRIMARY KEY (pull_request_id, reviewer_id),
    FOREIGN KEY (pull_request_id) REFERENCES pull_requests(id),
    FOREIGN KEY (reviewer_id) REFERENCES users(id)
);
