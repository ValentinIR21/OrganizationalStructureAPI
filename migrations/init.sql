-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS departments (
    id          SERIAL PRIMARY KEY, 
    name        VARCHAR(200) NOT NULL, 
    parent_id   INT REFERENCES departments(id) ON DELETE CASCADE, -- Проверяем что id есть в таблице
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- Проверка: имя не должно быть пустым после удаления пробелов
    CONSTRAINT check_dept_name_not_empty CHECK (length(trim(name)) > 0),
    -- Уникальность имени в рамках одного родителя (работает в Postgres 15+)
    UNIQUE NULLS NOT DISTINCT (parent_id, name)
);

CREATE TABLE IF NOT EXISTS employees (
    id            SERIAL PRIMARY KEY,
    department_id INT NOT NULL REFERENCES departments(id) ON DELETE CASCADE, -- Проверяем что id есть в таблице
    full_name     VARCHAR(200) NOT NULL,
    position      VARCHAR(200) NOT NULL,
    hired_at      DATE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT check_emp_name_not_empty CHECK (length(trim(full_name)) > 0),
    CONSTRAINT check_position_not_empty CHECK (length(trim(position)) > 0)
);

-- Индексы для ускорения выборок по дереву и сотрудникам
CREATE INDEX IF NOT EXISTS idx_dept_parent_id ON departments(parent_id);
CREATE INDEX IF NOT EXISTS idx_emp_dept_id ON employees(department_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS employees;
DROP TABLE IF EXISTS departments;
-- +goose StatementEnd