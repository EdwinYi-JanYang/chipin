-- +goose Up
CREATE EXTENSION IF NOT EXISTS citext;

-- A person who can take part in expenses. A placeholder has no google_subject: it was
-- added by name or email before that person signed in. Signing in with Google under a
-- placeholder's email claims it (sets google_subject, keeps the id and the ledger).
CREATE TABLE users (
    id UUID PRIMARY KEY,
    email CITEXT UNIQUE,
    google_subject TEXT UNIQUE,
    name TEXT NOT NULL,
    avatar_url TEXT NOT NULL DEFAULT '',
    default_currency TEXT NOT NULL DEFAULT 'USD',
    created_by_user_id UUID REFERENCES users (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (char_length(name) BETWEEN 1 AND 80),
    CHECK (default_currency ~ '^[A-Z]{3}$')
);

CREATE TABLE api_keys (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    token_hash TEXT NOT NULL UNIQUE,
    prefix TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_used_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ
);
CREATE INDEX api_keys_user_id_created_at_idx ON api_keys (user_id, created_at DESC);

CREATE TABLE agent_registrations (
    id UUID PRIMARY KEY,
    registration_type TEXT NOT NULL,
    status TEXT NOT NULL,
    login_hint TEXT NOT NULL,
    claim_token_hash TEXT NOT NULL UNIQUE,
    claim_token_expires_at TIMESTAMPTZ NOT NULL,
    client_ip TEXT NOT NULL DEFAULT '',
    client_user_agent TEXT NOT NULL DEFAULT '',
    claimed_by_user_id UUID REFERENCES users (id) ON DELETE CASCADE,
    claimed_at TIMESTAMPTZ,
    credential_issued_at TIMESTAMPTZ,
    last_polled_at TIMESTAMPTZ,
    api_key_id UUID REFERENCES api_keys (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (registration_type IN ('service_auth')),
    CHECK (status IN ('pending', 'claimed', 'issued'))
);
CREATE INDEX agent_registrations_status_expires_idx ON agent_registrations (status, claim_token_expires_at);

CREATE TABLE agent_claim_attempts (
    id UUID PRIMARY KEY,
    registration_id UUID NOT NULL REFERENCES agent_registrations (id) ON DELETE CASCADE,
    claim_attempt_token_hash TEXT NOT NULL UNIQUE,
    user_code_hash TEXT NOT NULL,
    failed_attempt_count INTEGER NOT NULL DEFAULT 0,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    CHECK (failed_attempt_count >= 0)
);
CREATE INDEX agent_claim_attempts_registration_id_idx ON agent_claim_attempts (registration_id);

-- Unordered pair stored with user_low_id < user_high_id.
CREATE TABLE friendships (
    user_low_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    user_high_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_low_id, user_high_id),
    CHECK (user_low_id < user_high_id)
);
CREATE INDEX friendships_user_high_id_idx ON friendships (user_high_id);

CREATE TABLE groups (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    kind TEXT NOT NULL DEFAULT 'other',
    default_currency TEXT NOT NULL,
    simplify_debts BOOLEAN NOT NULL DEFAULT TRUE,
    invite_token TEXT NOT NULL UNIQUE,
    created_by_user_id UUID NOT NULL REFERENCES users (id),
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (char_length(name) BETWEEN 1 AND 80),
    CHECK (kind IN ('home', 'trip', 'couple', 'other')),
    CHECK (default_currency ~ '^[A-Z]{3}$')
);

-- default_weight: the member's weight in the group's default split. NULL on every member
-- means the default split is equal.
CREATE TABLE group_members (
    group_id UUID NOT NULL REFERENCES groups (id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    default_weight INTEGER,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    removed_at TIMESTAMPTZ,
    PRIMARY KEY (group_id, user_id),
    CHECK (default_weight IS NULL OR default_weight > 0)
);
CREATE INDEX group_members_user_id_idx ON group_members (user_id) WHERE removed_at IS NULL;

-- kind 'expense': payers paid, shares owe. kind 'payment': one payer (the person who sent
-- money) and one share (the person who received it), both equal to total_minor.
CREATE TABLE expenses (
    id UUID PRIMARY KEY,
    group_id UUID REFERENCES groups (id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    description TEXT NOT NULL,
    category TEXT NOT NULL DEFAULT 'general',
    currency TEXT NOT NULL,
    total_minor BIGINT NOT NULL,
    split_method TEXT NOT NULL,
    extras_minor BIGINT NOT NULL DEFAULT 0,
    expense_date DATE NOT NULL,
    notes TEXT NOT NULL DEFAULT '',
    receipt_path TEXT,
    receipt_content_type TEXT,
    recurring_schedule_id UUID,
    created_by_user_id UUID NOT NULL REFERENCES users (id),
    updated_by_user_id UUID NOT NULL REFERENCES users (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CHECK (kind IN ('expense', 'payment')),
    CHECK (split_method IN ('equal', 'exact', 'percent', 'shares', 'adjustment', 'itemized')),
    CHECK (currency ~ '^[A-Z]{3}$'),
    CHECK (total_minor > 0),
    CHECK (extras_minor >= 0),
    CHECK (char_length(description) BETWEEN 1 AND 200)
);
CREATE INDEX expenses_group_date_idx ON expenses (group_id, expense_date DESC, created_at DESC, id DESC) WHERE deleted_at IS NULL;
CREATE INDEX expenses_date_idx ON expenses (expense_date DESC, created_at DESC, id DESC) WHERE deleted_at IS NULL;

CREATE TABLE expense_payers (
    expense_id UUID NOT NULL REFERENCES expenses (id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users (id),
    paid_minor BIGINT NOT NULL,
    PRIMARY KEY (expense_id, user_id),
    CHECK (paid_minor > 0)
);
CREATE INDEX expense_payers_user_id_idx ON expense_payers (user_id);

-- input_value keeps what the person typed for the split method (percent, share count,
-- exact or adjustment amount in minor units) so the editor can round-trip it.
CREATE TABLE expense_shares (
    expense_id UUID NOT NULL REFERENCES expenses (id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users (id),
    owed_minor BIGINT NOT NULL,
    input_value NUMERIC(20, 6),
    PRIMARY KEY (expense_id, user_id),
    CHECK (owed_minor >= 0)
);
CREATE INDEX expense_shares_user_id_idx ON expense_shares (user_id);

CREATE TABLE expense_items (
    id UUID PRIMARY KEY,
    expense_id UUID NOT NULL REFERENCES expenses (id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    name TEXT NOT NULL,
    amount_minor BIGINT NOT NULL,
    CHECK (amount_minor > 0),
    UNIQUE (expense_id, position)
);

CREATE TABLE expense_item_assignees (
    item_id UUID NOT NULL REFERENCES expense_items (id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users (id),
    PRIMARY KEY (item_id, user_id)
);

CREATE TABLE expense_comments (
    id UUID PRIMARY KEY,
    expense_id UUID NOT NULL REFERENCES expenses (id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users (id),
    body TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CHECK (char_length(body) BETWEEN 1 AND 2000)
);
CREATE INDEX expense_comments_expense_id_idx ON expense_comments (expense_id, created_at);

-- template_expense_id is copied (payers, shares, items) on each due date.
CREATE TABLE recurring_schedules (
    id UUID PRIMARY KEY,
    template_expense_id UUID NOT NULL REFERENCES expenses (id) ON DELETE CASCADE,
    frequency TEXT NOT NULL,
    next_date DATE NOT NULL,
    created_by_user_id UUID NOT NULL REFERENCES users (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    stopped_at TIMESTAMPTZ,
    CHECK (frequency IN ('weekly', 'biweekly', 'monthly', 'yearly'))
);
CREATE INDEX recurring_schedules_due_idx ON recurring_schedules (next_date) WHERE stopped_at IS NULL;
ALTER TABLE expenses ADD CONSTRAINT expenses_recurring_schedule_id_fkey
    FOREIGN KEY (recurring_schedule_id) REFERENCES recurring_schedules (id) ON DELETE SET NULL;

-- One row per thing that happened. payload is the typed event body defined in
-- internal/domain/activity; recipients get it in their feed and unread count.
CREATE TABLE activities (
    id UUID PRIMARY KEY,
    actor_user_id UUID REFERENCES users (id) ON DELETE SET NULL,
    via_agent BOOLEAN NOT NULL DEFAULT FALSE,
    kind TEXT NOT NULL,
    group_id UUID REFERENCES groups (id) ON DELETE CASCADE,
    expense_id UUID REFERENCES expenses (id) ON DELETE CASCADE,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX activities_group_id_idx ON activities (group_id, created_at DESC);
CREATE INDEX activities_expense_id_idx ON activities (expense_id, created_at DESC);

CREATE TABLE activity_recipients (
    activity_id UUID NOT NULL REFERENCES activities (id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    read_at TIMESTAMPTZ,
    PRIMARY KEY (activity_id, user_id)
);
CREATE INDEX activity_recipients_user_idx ON activity_recipients (user_id, activity_id DESC);
CREATE INDEX activity_recipients_unread_idx ON activity_recipients (user_id) WHERE read_at IS NULL;

-- +goose Down
DROP TABLE activity_recipients;
DROP TABLE activities;
ALTER TABLE expenses DROP CONSTRAINT expenses_recurring_schedule_id_fkey;
DROP TABLE recurring_schedules;
DROP TABLE expense_comments;
DROP TABLE expense_item_assignees;
DROP TABLE expense_items;
DROP TABLE expense_shares;
DROP TABLE expense_payers;
DROP TABLE expenses;
DROP TABLE group_members;
DROP TABLE groups;
DROP TABLE friendships;
DROP TABLE agent_claim_attempts;
DROP TABLE agent_registrations;
DROP TABLE api_keys;
DROP TABLE users;
