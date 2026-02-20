CREATE TABLE IF NOT EXISTS tasks (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    retry_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS dependencies (
    parent_task_id INT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    child_task_id INT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    PRIMARY KEY (parent_task_id, child_task_id)
);


INSERT INTO tasks (id, name, status) VALUES 
(1, 'Boil Water', 'pending'),
(2, 'Grind Coffee Beans', 'pending'),
(3, 'Brew Coffee', 'pending'),
(4, 'Froth Milk', 'pending'),
(5, 'Pour Milk', 'pending'),
(6, 'Serve Coffee', 'pending');

INSERT INTO dependencies (parent_task_id, child_task_id) VALUES (1, 3), (2, 3);
INSERT INTO dependencies (parent_task_id, child_task_id) VALUES (3, 5), (4, 5);
INSERT INTO dependencies (parent_task_id, child_task_id) VALUES (5, 6);

SELECT setval('tasks_id_seq', (SELECT MAX(id) FROM tasks));
