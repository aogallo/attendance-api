-- Application-owned schema only. No real account, privilege, or provider-auth seed.
CREATE TABLE administrative_identities (
    id uuid PRIMARY KEY,
    issuer text NOT NULL CHECK (length(issuer) > 0),
    subject text NOT NULL CHECK (length(subject) > 0),
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (issuer, subject)
);

CREATE TABLE platform_administrators (
    identity_id uuid PRIMARY KEY REFERENCES administrative_identities(id),
    assigned_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE organizations (
    id uuid PRIMARY KEY,
    name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 200 AND name = btrim(name)),
    initial_administrator_email text NOT NULL CHECK (
        octet_length(initial_administrator_email) BETWEEN 3 AND 254
        AND initial_administrator_email = btrim(initial_administrator_email)
    ),
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by uuid NOT NULL REFERENCES administrative_identities(id),
    CHECK (updated_at >= created_at)
);
