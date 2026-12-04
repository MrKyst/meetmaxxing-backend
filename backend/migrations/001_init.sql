CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE TABLE users (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 email TEXT NOT NULL UNIQUE,
 display_name TEXT NOT NULL,
 password_hash TEXT NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE meetings (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 organizer_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 title TEXT NOT NULL,
 description TEXT NOT NULL DEFAULT '',
 mode TEXT NOT NULL CHECK(mode IN ('bounded','free')),
 decision_mode TEXT NOT NULL CHECK(decision_mode IN ('organizer','automatic')),
 status TEXT NOT NULL DEFAULT 'voting' CHECK(status IN ('voting','finalized','cancelled')),
 deadline TIMESTAMPTZ,
 final_slot_id UUID,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE meeting_members (
 meeting_id UUID NOT NULL REFERENCES meetings(id) ON DELETE CASCADE,
 user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 role TEXT NOT NULL DEFAULT 'participant' CHECK(role IN ('organizer','admin','participant')),
 joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 PRIMARY KEY(meeting_id,user_id)
);
CREATE TABLE meeting_slots (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 meeting_id UUID NOT NULL REFERENCES meetings(id) ON DELETE CASCADE,
 starts_at TIMESTAMPTZ NOT NULL,
 ends_at TIMESTAMPTZ NOT NULL,
 priority SMALLINT NOT NULL DEFAULT 0,
 CHECK(ends_at > starts_at),
 UNIQUE(meeting_id,starts_at,ends_at)
);
ALTER TABLE meetings ADD CONSTRAINT fk_final_slot FOREIGN KEY(final_slot_id) REFERENCES meeting_slots(id) ON DELETE SET NULL;
CREATE TABLE votes (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 meeting_id UUID NOT NULL REFERENCES meetings(id) ON DELETE CASCADE,
 slot_id UUID NOT NULL REFERENCES meeting_slots(id) ON DELETE CASCADE,
 user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 availability TEXT NOT NULL CHECK(availability IN ('yes','maybe','no')),
 comment TEXT NOT NULL DEFAULT '',
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 UNIQUE(meeting_id,slot_id,user_id)
);
CREATE INDEX idx_members_user ON meeting_members(user_id);
CREATE INDEX idx_slots_meeting ON meeting_slots(meeting_id,starts_at);
CREATE INDEX idx_votes_meeting_slot ON votes(meeting_id,slot_id);
