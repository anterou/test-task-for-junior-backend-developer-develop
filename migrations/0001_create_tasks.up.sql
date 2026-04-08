CREATE TABLE IF NOT EXISTS tasks (
	id BIGSERIAL PRIMARY KEY,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	due_date TIMESTAMPTZ,
	recurrency_type TEXT,
	every_n_days INTEGER,
	day_of_month INTEGER,
	specific_dates TEXT[],
	is_even BOOLEAN
);

CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks (status);
