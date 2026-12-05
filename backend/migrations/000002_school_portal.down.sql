DROP TABLE IF EXISTS site_stats;
DROP TABLE IF EXISTS contact_messages;
DROP TABLE IF EXISTS admission_enquiries;

ALTER TABLE notices DROP COLUMN IF EXISTS is_important, DROP COLUMN IF EXISTS category;
ALTER TABLE teachers DROP COLUMN IF EXISTS designation;

DROP INDEX IF EXISTS idx_students_roll_no;
ALTER TABLE students
    DROP COLUMN IF EXISTS blood_group,
    DROP COLUMN IF EXISTS religion,
    DROP COLUMN IF EXISTS gender,
    DROP COLUMN IF EXISTS mother_name,
    DROP COLUMN IF EXISTS father_name;
