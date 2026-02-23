INSERT IGNORE INTO users (id, email, password_hash) VALUES
  (1, 'owner@example.com', '$2a$10$DUKdZi8kP5HHlyy4wPHGSuIoFCSacIpke1PEx34qP2pAwB//hA6GK'),
  (2, 'admin@example.com', '$2a$10$DUKdZi8kP5HHlyy4wPHGSuIoFCSacIpke1PEx34qP2pAwB//hA6GK'),
  (3, 'member@example.com', '$2a$10$DUKdZi8kP5HHlyy4wPHGSuIoFCSacIpke1PEx34qP2pAwB//hA6GK');

INSERT IGNORE INTO teams (id, name, created_by) VALUES
  (1, 'Core Team', 1);

INSERT IGNORE INTO team_members (user_id, team_id, role) VALUES
  (1, 1, 'owner'),
  (2, 1, 'admin'),
  (3, 1, 'member');

INSERT IGNORE INTO tasks (id, title, description, status, team_id, assignee_id, created_by) VALUES
  (1, 'Bootstrap project', 'initial setup', 'todo', 1, 3, 1),
  (2, 'Implement report query', 'top creators report', 'done', 1, 2, 1);
