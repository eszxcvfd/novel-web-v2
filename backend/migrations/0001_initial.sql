CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE novels (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    canonical_title text NOT NULL,
    original_language text NOT NULL,
    synopsis text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'ongoing' CHECK (status IN ('ongoing', 'completed', 'hiatus', 'cancelled')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE alternate_titles (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    novel_id uuid NOT NULL REFERENCES novels (id) ON DELETE CASCADE,
    title text NOT NULL,
    language text,
    source text,
    UNIQUE (novel_id, title)
);

CREATE TABLE creators (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    display_name text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE novel_creators (
    novel_id uuid NOT NULL REFERENCES novels (id) ON DELETE CASCADE,
    creator_id uuid NOT NULL REFERENCES creators (id) ON DELETE CASCADE,
    role text NOT NULL CHECK (role IN ('author', 'artist')),
    PRIMARY KEY (novel_id, creator_id, role)
);

CREATE TABLE genres (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL UNIQUE
);

CREATE TABLE tags (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL UNIQUE
);

CREATE TABLE novel_genres (
    novel_id uuid NOT NULL REFERENCES novels (id) ON DELETE CASCADE,
    genre_id uuid NOT NULL REFERENCES genres (id) ON DELETE CASCADE,
    PRIMARY KEY (novel_id, genre_id)
);

CREATE TABLE novel_tags (
    novel_id uuid NOT NULL REFERENCES novels (id) ON DELETE CASCADE,
    tag_id uuid NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    PRIMARY KEY (novel_id, tag_id)
);

CREATE TABLE translation_groups (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL UNIQUE,
    website_url text,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE translations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    novel_id uuid NOT NULL REFERENCES novels (id) ON DELETE CASCADE,
    translation_group_id uuid NOT NULL REFERENCES translation_groups (id),
    target_language text NOT NULL,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'completed', 'dropped')),
    publication_state text NOT NULL DEFAULT 'draft' CHECK (publication_state IN ('draft', 'published', 'archived')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (novel_id, translation_group_id, target_language)
);

CREATE TABLE chapters (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    translation_id uuid NOT NULL REFERENCES translations (id) ON DELETE CASCADE,
    display_label text NOT NULL,
    sort_order numeric(12, 3) NOT NULL,
    body text NOT NULL DEFAULT '',
    publication_state text NOT NULL DEFAULT 'draft' CHECK (publication_state IN ('draft', 'published', 'archived')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (translation_id, sort_order)
);

CREATE TABLE releases (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    translation_id uuid NOT NULL REFERENCES translations (id) ON DELETE CASCADE,
    translation_group_id uuid NOT NULL REFERENCES translation_groups (id),
    chapter_start_id uuid REFERENCES chapters (id),
    chapter_end_id uuid REFERENCES chapters (id),
    source_url text NOT NULL DEFAULT '',
    notes text NOT NULL DEFAULT '',
    publication_state text NOT NULL DEFAULT 'draft' CHECK (publication_state IN ('draft', 'published', 'archived')),
    published_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX translations_novel_id_idx ON translations (novel_id);
CREATE INDEX chapters_translation_id_sort_order_idx ON chapters (translation_id, sort_order);
CREATE INDEX releases_translation_id_published_at_idx ON releases (translation_id, published_at DESC);

CREATE TABLE reader_accounts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text NOT NULL UNIQUE,
    display_name text NOT NULL,
    role text NOT NULL DEFAULT 'reader' CHECK (role IN ('reader', 'editor', 'admin')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE follows (
    reader_account_id uuid NOT NULL REFERENCES reader_accounts (id) ON DELETE CASCADE,
    translation_id uuid NOT NULL REFERENCES translations (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (reader_account_id, translation_id)
);

CREATE TABLE reading_progress (
    reader_account_id uuid NOT NULL REFERENCES reader_accounts (id) ON DELETE CASCADE,
    translation_id uuid NOT NULL REFERENCES translations (id) ON DELETE CASCADE,
    latest_chapter_id uuid NOT NULL REFERENCES chapters (id) ON DELETE CASCADE,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (reader_account_id, translation_id)
);

CREATE TABLE bookmarks (
    reader_account_id uuid NOT NULL REFERENCES reader_accounts (id) ON DELETE CASCADE,
    chapter_id uuid NOT NULL REFERENCES chapters (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (reader_account_id, chapter_id)
);

CREATE TABLE notifications (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    reader_account_id uuid NOT NULL REFERENCES reader_accounts (id) ON DELETE CASCADE,
    release_id uuid NOT NULL REFERENCES releases (id) ON DELETE CASCADE,
    read_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (reader_account_id, release_id)
);
