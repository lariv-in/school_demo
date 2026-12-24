package lib

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/lariv-in/lariv/core"
	migration "github.com/lariv-in/lariv/plugins/migration/lib"
)

func installMigration(app *core.App) error {
	registry, ok := app.GetItem[*migration.Registry]("migrations")
	if !ok || registry == nil {
		return errors.New("migrations not found in the app bus")
	}
	registry.Add(busNamespace, migration.Migration{
		Name:    "create_school_students",
		Version: 1,
		Up:      createStudentsUp,
		Down:    createStudentsDown,
	})
	return nil
}

func createStudentsUp(ctx context.Context, tx pgx.Tx) error {
	statements := []string{
		`CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public`,
		`CREATE TABLE students (
			id bigserial PRIMARY KEY,
			created_at timestamptz,
			updated_at timestamptz,
			deleted_at timestamptz,
			created_by_id bigint NOT NULL REFERENCES users.users(id),
			user_id bigint UNIQUE REFERENCES users.users(id) ON DELETE SET NULL,
			student_no varchar(50) NOT NULL UNIQUE,
			dob date,
			roll_no varchar(20) NOT NULL DEFAULT '',
			first_name varchar(100) NOT NULL,
			last_name varchar(100) NOT NULL DEFAULT '',
			full_name varchar(220) NOT NULL,
			gender varchar(20) NOT NULL DEFAULT '',
			blood_group varchar(10) NOT NULL DEFAULT '',
			status varchar(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'transferred', 'graduated', 'archived')),
			admission_date date,
			guardian_name varchar(160) NOT NULL DEFAULT '',
			guardian_relation varchar(60) NOT NULL DEFAULT '',
			guardian_phone varchar(30) NOT NULL DEFAULT '',
			guardian_email varchar(160) NOT NULL DEFAULT '',
			address text NOT NULL DEFAULT '',
			city varchar(80) NOT NULL DEFAULT '',
			state varchar(80) NOT NULL DEFAULT '',
			pin_code varchar(12) NOT NULL DEFAULT '',
			parent_user_id bigint REFERENCES users.users(id) ON DELETE SET NULL,
			transacting_party_id bigint REFERENCES transacting_party.transacting_parties(id) ON DELETE SET NULL,
			remarks text NOT NULL DEFAULT ''
		)`,
		`CREATE INDEX idx_students_deleted_at ON students (deleted_at)`,
		`CREATE INDEX idx_students_user ON students (user_id)`,
		`CREATE INDEX idx_students_parent_user ON students (parent_user_id)`,
		`CREATE INDEX idx_students_name_trgm ON students USING gin (lower(full_name) public.gin_trgm_ops)`,
		`CREATE TABLE student_assets (
			student_id bigint NOT NULL REFERENCES students(id) ON DELETE CASCADE,
			node_id bigint NOT NULL REFERENCES filesystem.filesystem_nodes(id) ON DELETE CASCADE,
			PRIMARY KEY (student_id, node_id)
		)`,
		`CREATE TABLE academic_records (
			id bigserial PRIMARY KEY,
			created_at timestamptz,
			updated_at timestamptz,
			student_id bigint NOT NULL REFERENCES students(id) ON DELETE CASCADE,
			semester_id bigint NOT NULL REFERENCES school_academics.semesters(id) ON DELETE CASCADE,
			batch_id bigint REFERENCES school_academics.batches(id) ON DELETE SET NULL,
			roll_no varchar(20) NOT NULL DEFAULT '',
			enrolled_on date,
			status varchar(50) NOT NULL DEFAULT 'active',
			UNIQUE (student_id, semester_id)
		)`,
		`CREATE INDEX idx_academic_records_batch ON academic_records (batch_id)`,
		`CREATE TABLE batch_students (
			batch_id bigint NOT NULL REFERENCES school_academics.batches(id) ON DELETE CASCADE,
			student_id bigint NOT NULL REFERENCES students(id) ON DELETE CASCADE,
			PRIMARY KEY (batch_id, student_id)
		)`,
		`CREATE INDEX idx_batch_students_student ON batch_students (student_id)`,
		`CREATE TABLE course_students (
			course_id bigint NOT NULL REFERENCES school_academics.courses(id) ON DELETE CASCADE,
			student_id bigint NOT NULL REFERENCES students(id) ON DELETE CASCADE,
			PRIMARY KEY (course_id, student_id)
		)`,
		`CREATE INDEX idx_course_students_student ON course_students (student_id)`,
	}
	for _, stmt := range statements {
		if _, err := tx.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func createStudentsDown(ctx context.Context, tx pgx.Tx) error {
	for _, stmt := range []string{
		`DROP TABLE IF EXISTS course_students`,
		`DROP TABLE IF EXISTS batch_students`,
		`DROP TABLE IF EXISTS academic_records`,
		`DROP TABLE IF EXISTS student_assets`,
		`DROP TABLE IF EXISTS students`,
	} {
		if _, err := tx.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}
