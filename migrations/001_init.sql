CREATE TABLE users (
                       id BIGINT AUTO_INCREMENT PRIMARY KEY,
                       email VARCHAR(255) NOT NULL UNIQUE,
                       password_hash VARCHAR(255) NOT NULL,
                       created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB;


CREATE TABLE teams (
                       id BIGINT AUTO_INCREMENT PRIMARY KEY,
                       name VARCHAR(255) NOT NULL,
                       created_by BIGINT NOT NULL,
                       created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                       FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB;


CREATE TABLE team_members (
                              user_id BIGINT NOT NULL,
                              team_id BIGINT NOT NULL,
                              role ENUM('owner','admin','member') NOT NULL DEFAULT 'member',
                              PRIMARY KEY(user_id, team_id),
                              FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE,
                              FOREIGN KEY(team_id) REFERENCES teams(id) ON DELETE CASCADE,
                              INDEX idx_team_id(team_id),
                              INDEX idx_user_id(user_id)
) ENGINE=InnoDB;


CREATE TABLE tasks (
                       id BIGINT AUTO_INCREMENT PRIMARY KEY,
                       title VARCHAR(255) NOT NULL,
                       description TEXT,
                       status ENUM('todo','in_progress','done') DEFAULT 'todo',
                       team_id BIGINT NOT NULL,
                       assignee_id BIGINT NOT NULL,
                       created_by BIGINT NOT NULL,
                       created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                       updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                       FOREIGN KEY(team_id) REFERENCES teams(id) ON DELETE CASCADE,
                       FOREIGN KEY(assignee_id) REFERENCES users(id),
                       FOREIGN KEY(created_by) REFERENCES users(id),
                       INDEX idx_team_status(team_id, status),
                       INDEX idx_assignee_id(assignee_id)
) ENGINE=InnoDB;


CREATE TABLE task_history (
                              id BIGINT AUTO_INCREMENT PRIMARY KEY,
                              task_id BIGINT NOT NULL,
                              changed_by BIGINT NOT NULL,
                              field VARCHAR(100) NOT NULL,
                              old_value TEXT,
                              new_value TEXT,
                              created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                              FOREIGN KEY(task_id) REFERENCES tasks(id) ON DELETE CASCADE,
                              FOREIGN KEY(changed_by) REFERENCES users(id),
                              INDEX idx_task_id(task_id)
) ENGINE=InnoDB;


CREATE TABLE task_comments (
                               id BIGINT AUTO_INCREMENT PRIMARY KEY,
                               task_id BIGINT NOT NULL,
                               user_id BIGINT NOT NULL,
                               comment TEXT NOT NULL,
                               created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                               FOREIGN KEY(task_id) REFERENCES tasks(id) ON DELETE CASCADE,
                               FOREIGN KEY(user_id) REFERENCES users(id),
                               INDEX idx_task_id(task_id),
                               INDEX idx_user_id(user_id)
) ENGINE=InnoDB;