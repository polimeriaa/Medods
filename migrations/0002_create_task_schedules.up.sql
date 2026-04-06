CREATE TABLE IF NOT EXISTS task_schedules (
    id          BIGSERIAL PRIMARY KEY,
    title       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',

    -- тип расписания: daily | monthly | specific_dates | even_odd
    type        TEXT NOT NULL,

    -- для типа daily: каждые N дней (например, 1 = каждый день, 2 = через день)
    interval    INTEGER,

    -- для типа monthly: число месяца от 1 до 30
    day_of_month INTEGER,

    -- для типа specific_dates: массив конкретных дат
    dates       DATE[],

    -- для типа even_odd: 'even' (чётные) или 'odd' (нечётные)
    parity      TEXT,

    -- дата начала действия расписания
    start_date  DATE NOT NULL,

    -- дата окончания (NULL = бессрочно)
    end_date    DATE,

    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- связываем задачу с расписанием
ALTER TABLE tasks
    ADD COLUMN IF NOT EXISTS schedule_id    BIGINT REFERENCES task_schedules(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS scheduled_date DATE;
