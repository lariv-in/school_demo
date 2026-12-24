package lib

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/lariv-in/lariv/core"
	migration "github.com/lariv-in/lariv/plugins/migration/lib"
)

const (
	busNamespace    = "school_exams"
	AllowView       = "school_exams.view"
	AllowManage     = "school_exams.manage"
	DashboardAppKey = "school_exams"
)

func installMigration(app *core.App) error {
	registry, ok := app.GetItem[*migration.Registry]("migrations")
	if !ok || registry == nil {
		return errors.New("migrations not found in the app bus")
	}
	registry.Add(busNamespace, migration.Migration{
		Name:    "create_school_exams",
		Version: 1,
		Up:      createExamsUp,
		Down:    createExamsDown,
	})
	return nil
}

func createExamsUp(ctx context.Context, tx pgx.Tx) error {
	statements := []string{
		`CREATE TABLE exams (
			id bigserial PRIMARY KEY,
			created_at timestamptz,
			updated_at timestamptz,
			deleted_at timestamptz,
			semester_id bigint NOT NULL REFERENCES school_academics.semesters(id) ON DELETE CASCADE,
			title varchar(250) NOT NULL,
			duration_seconds integer,
			exam_at timestamptz,
			max_marks numeric(6,2) NOT NULL DEFAULT 100,
			exam_type varchar(24) NOT NULL DEFAULT 'mid_term' CHECK (exam_type IN ('unit_test', 'mid_term', 'final', 'practical')),
			start_date date,
			end_date date,
			passing_marks numeric(6,2) NOT NULL DEFAULT 33,
			is_published boolean NOT NULL DEFAULT false,
			remarks text NOT NULL DEFAULT ''
		)`,
		`CREATE UNIQUE INDEX uix_exams_semester_title ON exams (semester_id, lower(title)) WHERE deleted_at IS NULL`,
		`CREATE TABLE exam_marks (
			id bigserial PRIMARY KEY,
			created_at timestamptz,
			updated_at timestamptz,
			exam_id bigint NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
			batch_id bigint NOT NULL REFERENCES school_academics.batches(id),
			course_id bigint NOT NULL REFERENCES school_academics.courses(id),
			student_id bigint NOT NULL REFERENCES school_students.students(id) ON DELETE CASCADE,
			marks_obtained numeric(6,2),
			is_absent boolean NOT NULL DEFAULT false,
			remarks text NOT NULL DEFAULT '',
			entered_by_user_id bigint REFERENCES users.users(id) ON DELETE SET NULL,
			UNIQUE (exam_id, course_id, student_id)
		)`,
		`CREATE INDEX idx_exam_marks_student ON exam_marks (student_id)`,
		`CREATE INDEX idx_exam_marks_exam_batch ON exam_marks (exam_id, batch_id)`,
	}
	for _, stmt := range statements {
		if _, err := tx.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func createExamsDown(ctx context.Context, tx pgx.Tx) error {
	for _, stmt := range []string{`DROP TABLE IF EXISTS exam_marks`, `DROP TABLE IF EXISTS exams`} {
		if _, err := tx.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}
