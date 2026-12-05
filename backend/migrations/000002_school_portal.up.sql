-- Extra student details shown on the profile and marksheet
ALTER TABLE students
    ADD COLUMN IF NOT EXISTS father_name VARCHAR(255),
    ADD COLUMN IF NOT EXISTS mother_name VARCHAR(255),
    ADD COLUMN IF NOT EXISTS gender VARCHAR(10),
    ADD COLUMN IF NOT EXISTS religion VARCHAR(50),
    ADD COLUMN IF NOT EXISTS blood_group VARCHAR(5);

CREATE INDEX IF NOT EXISTS idx_students_roll_no ON students (roll_no);

-- Teacher designation for the public teacher list
ALTER TABLE teachers
    ADD COLUMN IF NOT EXISTS designation VARCHAR(100);

-- Notice board category and "important" flag
ALTER TABLE notices
    ADD COLUMN IF NOT EXISTS category VARCHAR(30) NOT NULL DEFAULT 'General',
    ADD COLUMN IF NOT EXISTS is_important BOOLEAN NOT NULL DEFAULT false;

-- Admission enquiries sent from the home page
CREATE TABLE IF NOT EXISTS admission_enquiries (
    id BIGSERIAL PRIMARY KEY,
    student_name VARCHAR(255) NOT NULL,
    class_wanted VARCHAR(20) NOT NULL,
    guardian_name VARCHAR(255) NOT NULL,
    phone VARCHAR(20) NOT NULL,
    email VARCHAR(255),
    message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Contact form messages sent from the home page
CREATE TABLE IF NOT EXISTS contact_messages (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255),
    phone VARCHAR(20),
    subject VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Small key/value counters (visitor count)
CREATE TABLE IF NOT EXISTS site_stats (
    key VARCHAR(50) PRIMARY KEY,
    value BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO site_stats (key, value) VALUES ('visitors', 0) ON CONFLICT (key) DO NOTHING;
