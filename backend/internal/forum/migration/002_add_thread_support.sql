-- Migration: Add Thread Support to Forum
-- Date: 2026-03-29
-- Reference: Mattermost Server Architecture

-- 1. 修改 forum_posts 表，添加线程支持
ALTER TABLE forum_posts
ADD COLUMN IF NOT EXISTS root_id VARCHAR(26),
ADD COLUMN IF NOT EXISTS parent_id VARCHAR(26),
ADD COLUMN IF NOT EXISTS depth INTEGER DEFAULT 0,
ADD COLUMN IF NOT EXISTS reply_count INTEGER DEFAULT 0,
ADD COLUMN IF NOT EXISTS last_edit_at BIGINT,
ADD COLUMN IF NOT EXISTS edit_count INTEGER DEFAULT 0;

-- 添加索引
CREATE INDEX IF NOT EXISTS idx_posts_root ON forum_posts(root_id, deleted_at) WHERE root_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_posts_parent ON forum_posts(parent_id, deleted_at) WHERE parent_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_posts_depth ON forum_posts(depth) WHERE depth > 0;

-- 2. 创建帖子路径表 (用于快速查询嵌套回复)
CREATE TABLE IF NOT EXISTS forum_post_paths (
    id VARCHAR(26) PRIMARY KEY DEFAULT gen_random_uuid()::text,
    post_id VARCHAR(26) NOT NULL,
    ancestor_id VARCHAR(26) NOT NULL,
    depth INTEGER NOT NULL,
    created_at BIGINT DEFAULT extract(epoch from now()) * 1000,
    UNIQUE(post_id, ancestor_id)
);

CREATE INDEX IF NOT EXISTS idx_post_paths_post ON forum_post_paths(post_id);
CREATE INDEX IF NOT EXISTS idx_post_paths_ancestor ON forum_post_paths(ancestor_id);

-- 3. 创建表情反应表
CREATE TABLE IF NOT EXISTS forum_reactions (
    id VARCHAR(26) PRIMARY KEY DEFAULT gen_random_uuid()::text,
    post_id VARCHAR(26) NOT NULL,
    user_id VARCHAR(26) NOT NULL,
    emoji_name VARCHAR(64) NOT NULL,
    create_at BIGINT DEFAULT extract(epoch from now()) * 1000,
    UNIQUE(post_id, user_id, emoji_name)
);

CREATE INDEX IF NOT EXISTS idx_reactions_post ON forum_reactions(post_id);
CREATE INDEX IF NOT EXISTS idx_reactions_user ON forum_reactions(user_id);
CREATE INDEX IF NOT EXISTS idx_reactions_emoji ON forum_reactions(emoji_name);

-- 4. 修改 forum_topics 表，添加最后回复信息
ALTER TABLE forum_topics
ADD COLUMN IF NOT EXISTS last_post_at BIGINT,
ADD COLUMN IF NOT EXISTS last_post_user_id VARCHAR(26),
ADD COLUMN IF NOT EXISTS last_post_user_name VARCHAR(64);

CREATE INDEX IF NOT EXISTS idx_topics_last_post ON forum_topics(last_post_at DESC) WHERE last_post_at IS NOT NULL;

-- 5. 创建编辑历史表
CREATE TABLE IF NOT EXISTS forum_edit_history (
    id VARCHAR(26) PRIMARY KEY DEFAULT gen_random_uuid()::text,
    post_id VARCHAR(26) NOT NULL,
    user_id VARCHAR(26) NOT NULL,
    old_content TEXT,
    new_content TEXT,
    edit_reason VARCHAR(256),
    created_at BIGINT DEFAULT extract(epoch from now()) * 1000
);

CREATE INDEX IF NOT EXISTS idx_edit_history_post ON forum_edit_history(post_id, created_at DESC);

-- 6. 创建 WebSocket 会话表 (用于多实例部署)
CREATE TABLE IF NOT EXISTS forum_websocket_sessions (
    id VARCHAR(26) PRIMARY KEY DEFAULT gen_random_uuid()::text,
    user_id VARCHAR(26) NOT NULL,
    server_id VARCHAR(64) NOT NULL,  -- 服务器实例ID
    connection_id VARCHAR(64) NOT NULL,
    subscribed_channels TEXT[],  -- 订阅的频道
    last_ping_at BIGINT DEFAULT extract(epoch from now()) * 1000,
    created_at BIGINT DEFAULT extract(epoch from now()) * 1000
);

CREATE INDEX IF NOT EXISTS idx_ws_sessions_user ON forum_websocket_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_ws_sessions_server ON forum_websocket_sessions(server_id);
CREATE INDEX IF NOT EXISTS idx_ws_sessions_ping ON forum_websocket_sessions(last_ping_at);

-- 7. 更新现有数据
-- 将现有评论的 topic_id 作为 root_id
UPDATE forum_posts
SET root_id = topic_id
WHERE parent_id IS NULL AND root_id IS NULL;

-- 8. 创建触发器函数：自动更新 reply_count
CREATE OR REPLACE FUNCTION update_post_reply_count()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        -- 更新父帖子的 reply_count
        IF NEW.parent_id IS NOT NULL THEN
            UPDATE forum_posts
            SET reply_count = reply_count + 1
            WHERE id = NEW.parent_id;
        END IF;

        -- 更新根帖子的 reply_count
        IF NEW.root_id IS NOT NULL AND NEW.root_id != NEW.id THEN
            UPDATE forum_posts
            SET reply_count = reply_count + 1
            WHERE id = NEW.root_id;
        END IF;

        -- 更新主题的 last_post 信息
        UPDATE forum_topics
        SET last_post_at = NEW.created_at,
            last_post_user_id = NEW.user_id,
            last_post_user_name = NEW.user_name,
            post_count = post_count + 1
        WHERE id = NEW.topic_id;

    ELSIF TG_OP = 'DELETE' THEN
        -- 更新父帖子的 reply_count
        IF OLD.parent_id IS NOT NULL THEN
            UPDATE forum_posts
            SET reply_count = GREATEST(0, reply_count - 1)
            WHERE id = OLD.parent_id;
        END IF;

        -- 更新根帖子的 reply_count
        IF OLD.root_id IS NOT NULL AND OLD.root_id != OLD.id THEN
            UPDATE forum_posts
            SET reply_count = GREATEST(0, reply_count - 1)
            WHERE id = OLD.root_id;
        END IF;
    END IF;

    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

-- 创建触发器
DROP TRIGGER IF EXISTS trg_update_reply_count ON forum_posts;
CREATE TRIGGER trg_update_reply_count
    AFTER INSERT OR DELETE ON forum_posts
    FOR EACH ROW
    EXECUTE FUNCTION update_post_reply_count();

-- 9. 创建视图：帖子完整信息 (包含反应)
CREATE OR REPLACE VIEW forum_posts_with_reactions AS
SELECT
    p.*,
    COALESCE(
        jsonb_agg(
            jsonb_build_object(
                'id', r.id,
                'emoji_name', r.emoji_name,
                'user_id', r.user_id,
                'create_at', r.create_at
            ) ORDER BY r.create_at
        ) FILTER (WHERE r.id IS NOT NULL),
        '[]'::jsonb
    ) as reactions
FROM forum_posts p
LEFT JOIN forum_reactions r ON p.id = r.post_id
WHERE p.deleted_at = 0
GROUP BY p.id;

-- 10. 添加注释
COMMENT ON TABLE forum_post_paths IS '帖子路径表，用于快速查询嵌套回复关系';
COMMENT ON TABLE forum_reactions IS '表情反应表';
COMMENT ON TABLE forum_edit_history IS '帖子编辑历史';
COMMENT ON TABLE forum_websocket_sessions IS 'WebSocket 会话表，用于多实例部署';

COMMENT ON COLUMN forum_posts.root_id IS '根帖子ID，用于线程';
COMMENT ON COLUMN forum_posts.parent_id IS '直接父帖子ID，用于嵌套回复';
COMMENT ON COLUMN forum_posts.depth IS '嵌套深度，0表示根帖子';
