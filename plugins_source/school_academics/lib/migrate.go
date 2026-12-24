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
		return errors.New("migrations not found in the app bus; is lariv.migration installed?")
	}
	registry.Add(busNamespace, migration.Migration{
		Name:    "create_school_academics",
		Version: 1,
		Up:      createAcademicsUp,
		Down:    createAcademicsDown,
	})
	return nil
}

func createAcademicsUp(ctx context.Context, tx pgx.Tx) error {
	statements := []string{
		`CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public`,
		`CREATE TABLE programs (
			id bigserial PRIMARY KEY,
			created_at timestamptz,
			updated_at timestamptz,
			deleted_at timestamptz,
			name varchar(200) NOT NULL,
			code varchar(50) NOT NULL UNIQUE,
			description text NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE semesters (
			id bigserial PRIMARY KEY,
			created_at timestamptz,
			updated_at timestamptz,
			deleted_at timestamptz,
			name varchar(250) NOT NULL,
			code varchar(50) UNIQUE,
			start_at timestamptz NOT NULL,
			end_at timestamptz NOT NULL,
			is_active boolean NOT NULL DEFAULT true,
			is_current boolean NOT NULL DEFAULT false
		)`,
		`CREATE TABLE teachers (
			id bigserial PRIMARY KEY,
			created_at timestamptz,
			updated_at timestamptz,
			deleted_at timestamptz,
			user_id bigint NOT NULL UNIQUE REFERENCES users.users(id) ON DELETE CASCADE,
			profile_photo_id bigint REFERENCES filesystem.filesystem_nodes(id) ON DELETE SET NULL,
			code varchar(50) NOT NULL UNIQUE,
			qualifications text NOT NULL DEFAULT ''
		)`,
		`CREATE INDEX idx_teachers_user ON teachers (user_id)`,
		`CREATE TABLE teacher_assets (
			teacher_id bigint NOT NULL REFERENCES teachers(id) ON DELETE CASCADE,
			node_id bigint NOT NULL REFERENCES filesystem.filesystem_nodes(id) ON DELETE CASCADE,
			PRIMARY KEY (teacher_id, node_id)
		)`,
		`CREATE TABLE batches (
			id bigserial PRIMARY KEY,
			created_at timestamptz,
			updated_at timestamptz,
			deleted_at timestamptz,
			semester_id bigint NOT NULL REFERENCES semesters(id) ON DELETE CASCADE,
			program_id bigint REFERENCES programs(id) ON DELETE SET NULL,
			name varchar(200) NOT NULL,
			code varchar(50) NOT NULL UNIQUE,
			level varchar(50) NOT NULL DEFAULT '',
			is_active boolean NOT NULL DEFAULT true,
			description text NOT NULL DEFAULT '',
			grade_level integer NOT NULL DEFAULT 1,
			room_number varchar(40),
			capacity integer NOT NULL DEFAULT 40,
			periods_per_day integer NOT NULL DEFAULT 5 CHECK (periods_per_day BETWEEN 1 AND 12),
			class_teacher_id bigint REFERENCES teachers(id) ON DELETE SET NULL
		)`,
		`CREATE INDEX idx_batches_semester ON batches (semester_id)`,
		`CREATE INDEX idx_batches_program ON batches (program_id)`,
		`CREATE INDEX idx_batches_teacher ON batches (class_teacher_id)`,
		`CREATE TABLE courses (
			id bigserial PRIMARY KEY,
			created_at timestamptz,
			updated_at timestamptz,
			deleted_at timestamptz,
			name varchar(200) NOT NULL,
			code varchar(50) NOT NULL,
			level varchar(50) NOT NULL DEFAULT '',
			subject varchar(50),
			is_active boolean NOT NULL DEFAULT true,
			description text NOT NULL DEFAULT '',
			department varchar(80),
			is_elective boolean NOT NULL DEFAULT false,
			max_marks numeric(6,2) NOT NULL DEFAULT 100
		)`,
		`CREATE INDEX idx_courses_code ON courses (lower(code))`,
		`CREATE TABLE batch_courses (
			id bigserial PRIMARY KEY,
			created_at timestamptz,
			batch_id bigint NOT NULL REFERENCES batches(id) ON DELETE CASCADE,
			course_id bigint NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
			teacher_id bigint REFERENCES teachers(id) ON DELETE SET NULL,
			periods_per_week integer NOT NULL DEFAULT 5,
			UNIQUE (batch_id, course_id)
		)`,
		`CREATE TABLE batch_teachers (
			batch_id bigint NOT NULL REFERENCES batches(id) ON DELETE CASCADE,
			teacher_id bigint NOT NULL REFERENCES teachers(id) ON DELETE CASCADE,
			PRIMARY KEY (batch_id, teacher_id)
		)`,
		`CREATE TABLE course_teachers (
			course_id bigint NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
			teacher_id bigint NOT NULL REFERENCES teachers(id) ON DELETE CASCADE,
			PRIMARY KEY (course_id, teacher_id)
		)`,
		`CREATE TABLE timetable_slots (
			id bigserial PRIMARY KEY,
			created_at timestamptz,
			updated_at timestamptz,
			batch_id bigint NOT NULL REFERENCES batches(id) ON DELETE CASCADE,
			course_id bigint REFERENCES courses(id) ON DELETE SET NULL,
			teacher_id bigint REFERENCES teachers(id) ON DELETE SET NULL,
			day_of_week integer NOT NULL CHECK (day_of_week BETWEEN 1 AND 7),
			period_no integer NOT NULL CHECK (period_no BETWEEN 1 AND 12),
			start_time time NOT NULL,
			end_time time NOT NULL,
			room_number varchar(40),
			UNIQUE (batch_id, day_of_week, period_no)
		)`,
	}
	for _, stmt := range statements {
		if _, err := tx.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func createAcademicsDown(ctx context.Context, tx pgx.Tx) error {
	statements := []string{
		`DROP TABLE IF EXISTS timetable_slots`,
		`DROP TABLE IF EXISTS course_teachers`,
		`DROP TABLE IF EXISTS batch_teachers`,
		`DROP TABLE IF EXISTS batch_courses`,
		`DROP TABLE IF EXISTS courses`,
		`DROP TABLE IF EXISTS batches`,
		`DROP TABLE IF EXISTS teacher_assets`,
		`DROP TABLE IF EXISTS teachers`,
		`DROP TABLE IF EXISTS semesters`,
		`DROP TABLE IF EXISTS programs`,
	}
	for _, stmt := range statements {
		if _, err := tx.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}
