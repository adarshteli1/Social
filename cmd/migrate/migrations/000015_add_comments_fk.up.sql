DELETE FROM comments WHERE post_id NOT IN (SELECT post_id FROM posts);
DELETE FROM comments WHERE user_id NOT IN (SELECT user_id FROM users);

ALTER TABLE comments
	ADD CONSTRAINT fk_comments_post
	FOREIGN KEY (post_id) REFERENCES posts (post_id) ON DELETE CASCADE;

ALTER TABLE comments
	ADD CONSTRAINT fk_comments_user
	FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE CASCADE;