-- +goose Up
CREATE TABLE users (
 id BIGSERIAL PRIMARY KEY, username varchar(60) NOT NULL UNIQUE,
 display_name text NOT NULL, avatar text NOT NULL, bio text NOT NULL DEFAULT '',
 password_hash text NOT NULL DEFAULT '', recovery_hash text NOT NULL DEFAULT '',
 role text NOT NULL DEFAULT 'member' CHECK(role IN ('admin','member','demo')),
 banned boolean NOT NULL DEFAULT false, settings jsonb NOT NULL DEFAULT '{}',
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX user_names ON users(lower(username));
CREATE TABLE sessions (
 digest char(64) PRIMARY KEY, user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 expires_at timestamptz NOT NULL
);
CREATE INDEX session_owner ON sessions(user_id);
CREATE INDEX session_expiry ON sessions(expires_at);
CREATE TABLE categories (
 slug text PRIMARY KEY, name text NOT NULL UNIQUE, description text NOT NULL DEFAULT '',
 color text NOT NULL DEFAULT 'blue', position integer NOT NULL DEFAULT 20,
 admin_only boolean NOT NULL DEFAULT false
);
INSERT INTO categories (slug,name,description,color,position,admin_only) VALUES
 ('notes','学习笔记','整理课程、读书摘录与实验记录。','blue',1,false),
 ('games','游戏手记','写下通关感想，彼此分享旅途中的小事。','purple',2,false),
 ('life','日常分享','书桌、旅途和生活里惦记的小事。','green',3,false),
 ('tech','技术交流','编程、开发工具和问题讨论。','blue',4,false),
 ('galgame','Galgame','聊聊视觉小说的故事、美术与音乐。','purple',5,false),
 ('guides','攻略分享','从开局到全收集，一起补完游戏地图。','green',6,false),
 ('lounge','闲聊','随便坐坐，聊聊近况。','orange',7,false),
 ('news','站务公告','社区说明、更新和建议。','orange',8,true);
CREATE TABLE posts (
 id BIGSERIAL PRIMARY KEY, author_id bigint NOT NULL REFERENCES users(id),
 category text NOT NULL REFERENCES categories(slug), title text NOT NULL, summary text NOT NULL DEFAULT '',
 content text NOT NULL, status text NOT NULL CHECK(status IN ('public','private','draft','shared')),
 folder text NOT NULL DEFAULT '', tags jsonb NOT NULL DEFAULT '[]', readers jsonb NOT NULL DEFAULT '[]',
 attachments jsonb NOT NULL DEFAULT '[]', game jsonb,
 views bigint NOT NULL DEFAULT 0, featured boolean NOT NULL DEFAULT false, pinned boolean NOT NULL DEFAULT false,
 revision int NOT NULL DEFAULT 1, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 published_at timestamptz, deleted_at timestamptz
);
CREATE INDEX post_feed ON posts(status, published_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX author_index ON posts(author_id, updated_at DESC);
CREATE INDEX post_assets ON posts USING gin(attachments);
CREATE INDEX post_tags ON posts USING gin(tags);
CREATE TABLE revisions (
 post_id bigint NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
 revision integer NOT NULL, snapshot jsonb NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY (post_id,revision)
);
CREATE TABLE media (
 id uuid PRIMARY KEY, owner_id bigint NOT NULL REFERENCES users(id), name text NOT NULL,
 mime text NOT NULL, size bigint NOT NULL, kind text NOT NULL CHECK(kind IN ('image','background')),
 state text NOT NULL DEFAULT 'ready', preview boolean NOT NULL DEFAULT false,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX owner_media ON media(owner_id,created_at DESC);
CREATE TABLE comments (
 id BIGSERIAL PRIMARY KEY, post_id bigint NOT NULL REFERENCES posts(id), author_id bigint NOT NULL REFERENCES users(id),
 parent_id bigint REFERENCES comments(id), body text NOT NULL, image uuid REFERENCES media(id),
 created_at timestamptz NOT NULL DEFAULT now(), deleted boolean NOT NULL DEFAULT false
);
CREATE INDEX comments_order ON comments(post_id, created_at);
CREATE TABLE interactions (
 user_id bigint NOT NULL REFERENCES users(id), kind text NOT NULL CHECK(kind IN ('like','bookmark','follow','block','cheer','history')),
 target bigint NOT NULL, folder text NOT NULL DEFAULT '', created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(user_id,kind,target)
);
CREATE INDEX interaction_count ON interactions(kind,target);
CREATE TABLE notifications (
 id BIGSERIAL PRIMARY KEY, user_id bigint NOT NULL REFERENCES users(id), actor_id bigint NOT NULL REFERENCES users(id),
 post_id bigint REFERENCES posts(id), message text NOT NULL, seen boolean NOT NULL DEFAULT false, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX notification_list ON notifications(user_id,created_at DESC);
CREATE TABLE reports (
 id BIGSERIAL PRIMARY KEY, reporter_id bigint NOT NULL REFERENCES users(id),
 post_id bigint NOT NULL REFERENCES posts(id), comment_id bigint REFERENCES comments(id),
 reason text NOT NULL, resolved boolean NOT NULL DEFAULT false, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE site_flags(name text PRIMARY KEY, value text NOT NULL);
-- +goose Down
DROP TABLE site_flags, reports, notifications, interactions, comments, media, revisions, posts, categories, sessions, users;
