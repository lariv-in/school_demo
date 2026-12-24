package lib

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/lariv-in/lariv/core"
	migration "github.com/lariv-in/lariv/plugins/migration/lib"
)

const (
	busNamespace    = "school_attendance"
	AllowView       = "school_attendance.view"
	AllowMark       = "school_attendance.mark"
	DashboardAppKey = "school_attendance"
)

func installMigration(app *core.App) error {
	registry, ok := app.GetItem[*migration.Registry]("migrations")
	if !ok || registry == nil {
		return errors.New("migrations not found in the app bus")
	}
	registry.Add(busNamespace, migration.Migration{
		Name:    "create_school_attendance",
		Version: 1,
		Up:      createAttendanceUp,
		Down:    createAttendanceDown,
	})
	return nil
}

func createAttendanceUp(ctx context.Context, tx pgx.Tx) error {
	statements := []string{
		`CREATE TABLE attendance_sessions (
			id bigserial PRIMARY KEY,
			created_at timestamptz,
			updated_at timestamptz,
			batch_id bigint NOT NULL REFERENCES school_academics.batches(id) ON DELETE CASCADE,
			attendance_date date NOT NULL,
			taken_by_user_id bigint NOT NULL REFERENCES users.users(id),
			remarks text NOT NULL DEFAULT '',
			UNIQUE (batch_id, attendance_date)
		)`,
		`CREATE TABLE attendance_entries (
			id bigserial PRIMARY KEY,
			created_at timestamptz,
			updated_at timestamptz,
			session_id bigint NOT NULL REFERENCES attendance_sessions(id) ON DELETE CASCADE,
			student_id bigint NOT NULL REFERENCES school_students.students(id) ON DELETE CASCADE,
			status varchar(16) NOT NULL CHECK (status IN ('present', 'absent', 'late', 'excused')),
			note text NOT NULL DEFAULT '',
			UNIQUE (session_id, student_id)
		)`,
		`CREATE INDEX idx_attendance_entries_student ON attendance_entries (student_id)`,
		`CREATE INDEX idx_attendance_sessions_date ON attendance_sessions (attendance_date DESC)`,
	}
	for _, stmt := range statements {
		if _, err := tx.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func createAttendanceDown(ctx context.Context, tx pgx.Tx) error {
	for _, stmt := range []string{`DROP TABLE IF EXISTS attendance_entries`, `DROP TABLE IF EXISTS attendance_sessions`} {
		if _, err := tx.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}
