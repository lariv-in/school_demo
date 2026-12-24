package lib

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lariv-in/lariv/plugins/school_attendance/lib/fragments"
	common "github.com/lariv-in/lariv/plugins/school_common/lib"
)

type RegisterRow struct {
	StudentID int64
	StudentNo string
	RollNo    string
	FullName  string
	Status    string
	Note      string
}

type HistoryRow struct {
	SessionID int64
	Date      string
	BatchID   int64
	BatchName string
	TakenBy   string
	Present   int
	Absent    int
	Late      int
	Total     int
}

type LowAttendanceRow struct {
	StudentID     int64
	FullName      string
	BatchName     string
	GuardianName  string
	GuardianPhone string
	TotalDays     int
	PresentDays   int
	Percent       float64
}

type BatchChecklistRow struct {
	BatchID   int64
	BatchName string
	Marked    bool
	Present   int
	Absent    int
	Total     int
	TakenBy   string
	Rate      float64
}

type TrendPoint struct {
	Label   string
	Percent float64
}

func validStatus(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "absent", "late", "excused":
		return strings.ToLower(strings.TrimSpace(s))
	default:
		return "present"
	}
}

func getRegister(ctx context.Context, pool *pgxpool.Pool, batchID int64, dateStr string) ([]RegisterRow, error) {
	rows, err := pool.Query(ctx, `
		SELECT st.id, st.student_no, COALESCE(NULLIF(ar.roll_no, ''), st.roll_no), st.full_name,
		       COALESCE(ae.status, 'present'), COALESCE(ae.note, '')
		FROM school_students.academic_records ar
		JOIN school_students.students st ON st.id = ar.student_id
		LEFT JOIN school_attendance.attendance_sessions s ON s.batch_id = ar.batch_id AND s.attendance_date = $2::date
		LEFT JOIN school_attendance.attendance_entries ae ON ae.session_id = s.id AND ae.student_id = st.id
		WHERE ar.batch_id = $1 AND ar.status = 'active' AND st.deleted_at IS NULL AND st.status = 'active'
		ORDER BY COALESCE(NULLIF(ar.roll_no, ''), st.roll_no, '9999'), st.full_name ASC`, batchID, dateStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RegisterRow
	for rows.Next() {
		var r RegisterRow
		if err := rows.Scan(&r.StudentID, &r.StudentNo, &r.RollNo, &r.FullName, &r.Status, &r.Note); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func getRegisterRemarks(ctx context.Context, pool *pgxpool.Pool, batchID int64, dateStr string) string {
	var rem string
	_ = pool.QueryRow(ctx, `SELECT remarks FROM school_attendance.attendance_sessions WHERE batch_id = $1 AND attendance_date = $2::date`, batchID, dateStr).Scan(&rem)
	return rem
}

func saveRegister(ctx context.Context, pool *pgxpool.Pool, batchID int64, dateStr string, userID int64, remarks string, marks map[int64]string, notes map[int64]string) error {
	if batchID <= 0 {
		return common.ValidationError{Message: "Batch is required."}
	}
	if _, err := time.Parse("2006-01-02", dateStr); err != nil {
		return common.ValidationError{Message: "Date must be YYYY-MM-DD."}
	}
	now := time.Now().UTC()
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var sessionID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO school_attendance.attendance_sessions (created_at, updated_at, batch_id, attendance_date, taken_by_user_id, remarks)
		VALUES ($1, $1, $2, $3::date, $4, $5)
		ON CONFLICT (batch_id, attendance_date)
		DO UPDATE SET updated_at = EXCLUDED.updated_at, taken_by_user_id = EXCLUDED.taken_by_user_id, remarks = EXCLUDED.remarks
		RETURNING id`, now, batchID, dateStr, userID, strings.TrimSpace(remarks)).Scan(&sessionID)
	if err != nil {
		return err
	}
	for studentID, status := range marks {
		_, err = tx.Exec(ctx, `
			INSERT INTO school_attendance.attendance_entries (created_at, updated_at, session_id, student_id, status, note)
			VALUES ($1, $1, $2, $3, $4, $5)
			ON CONFLICT (session_id, student_id)
			DO UPDATE SET updated_at = EXCLUDED.updated_at, status = EXCLUDED.status, note = EXCLUDED.note`,
			now, sessionID, studentID, validStatus(status), strings.TrimSpace(notes[studentID]))
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func listHistory(ctx context.Context, pool *pgxpool.Pool, batchID int64, fromDate, toDate string) ([]HistoryRow, error) {
	sql := `
		SELECT s.id, to_char(s.attendance_date, 'YYYY-MM-DD'), s.batch_id, (b.name || ' (' || b.code || ')'),
		       COALESCE(u.name, ''),
		       count(ae.id) FILTER (WHERE ae.status = 'present')::int,
		       count(ae.id) FILTER (WHERE ae.status = 'absent')::int,
		       count(ae.id) FILTER (WHERE ae.status = 'late')::int,
		       count(ae.id)::int
		FROM school_attendance.attendance_sessions s
		JOIN school_academics.batches b ON b.id = s.batch_id
		LEFT JOIN users.users u ON u.id = s.taken_by_user_id
		LEFT JOIN school_attendance.attendance_entries ae ON ae.session_id = s.id`
	conds := []string{}
	args := []any{}
	if batchID > 0 {
		args = append(args, batchID)
		conds = append(conds, "s.batch_id = $"+strconv.Itoa(len(args)))
	}
	if fromDate != "" {
		if _, err := time.Parse("2006-01-02", fromDate); err == nil {
			args = append(args, fromDate)
			conds = append(conds, "s.attendance_date >= $"+strconv.Itoa(len(args))+"::date")
		}
	}
	if toDate != "" {
		if _, err := time.Parse("2006-01-02", toDate); err == nil {
			args = append(args, toDate)
			conds = append(conds, "s.attendance_date <= $"+strconv.Itoa(len(args))+"::date")
		}
	}
	if len(conds) > 0 {
		sql += " WHERE " + strings.Join(conds, " AND ")
	}
	sql += ` GROUP BY s.id, s.attendance_date, s.batch_id, b.name, b.code, u.name
		ORDER BY s.attendance_date DESC, b.name ASC LIMIT 100`
	rows, err := pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HistoryRow
	for rows.Next() {
		var h HistoryRow
		if err := rows.Scan(&h.SessionID, &h.Date, &h.BatchID, &h.BatchName, &h.TakenBy, &h.Present, &h.Absent, &h.Late, &h.Total); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func getStudentAttendanceSummary(ctx context.Context, pool *pgxpool.Pool, studentID int64) (StudentSummaryData, []fragments.RecentEntryView, error) {
	var sum StudentSummaryData
	err := pool.QueryRow(ctx, `
		SELECT count(*)::int,
		       count(*) FILTER (WHERE status = 'present')::int,
		       count(*) FILTER (WHERE status = 'absent')::int,
		       count(*) FILTER (WHERE status = 'late')::int,
		       count(*) FILTER (WHERE status = 'excused')::int
		FROM school_attendance.attendance_entries
		WHERE student_id = $1`, studentID).Scan(&sum.TotalDays, &sum.Present, &sum.Absent, &sum.Late, &sum.Excused)
	if err != nil {
		return sum, nil, err
	}
	rows, err := pool.Query(ctx, `
		SELECT to_char(s.attendance_date, 'DD Mon YYYY'), ae.status, ae.note
		FROM school_attendance.attendance_entries ae
		JOIN school_attendance.attendance_sessions s ON s.id = ae.session_id
		WHERE ae.student_id = $1
		ORDER BY s.attendance_date DESC LIMIT 10`, studentID)
	if err != nil {
		return sum, nil, err
	}
	defer rows.Close()
	var recents []fragments.RecentEntryView
	for rows.Next() {
		var r fragments.RecentEntryView
		if err := rows.Scan(&r.Date, &r.Status, &r.Note); err != nil {
			return sum, nil, err
		}
		r.StatusStyle = common.StatusBadgeStyle(r.Status)
		recents = append(recents, r)
	}
	return sum, recents, rows.Err()
}

func todayBatchChecklist(ctx context.Context, pool *pgxpool.Pool, dateStr string) ([]BatchChecklistRow, error) {
	rows, err := pool.Query(ctx, `
		SELECT b.id, (b.name || ' (' || b.code || ')'),
		       (s.id IS NOT NULL) AS marked,
		       COALESCE(u.name, ''),
		       count(ae.id) FILTER (WHERE ae.status IN ('present', 'late'))::int,
		       count(ae.id) FILTER (WHERE ae.status = 'absent')::int,
		       count(ae.id)::int
		FROM school_academics.batches b
		LEFT JOIN school_attendance.attendance_sessions s ON s.batch_id = b.id AND s.attendance_date = $1::date
		LEFT JOIN users.users u ON u.id = s.taken_by_user_id
		LEFT JOIN school_attendance.attendance_entries ae ON ae.session_id = s.id
		WHERE b.deleted_at IS NULL
		GROUP BY b.id, b.grade_level, b.name, b.code, s.id, u.name
		ORDER BY b.grade_level ASC, b.name ASC, b.code ASC`, dateStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BatchChecklistRow
	for rows.Next() {
		var r BatchChecklistRow
		if err := rows.Scan(&r.BatchID, &r.BatchName, &r.Marked, &r.TakenBy, &r.Present, &r.Absent, &r.Total); err != nil {
			return nil, err
		}
		if r.Total > 0 {
			r.Rate = float64(r.Present) * 100.0 / float64(r.Total)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func attendanceTrend(ctx context.Context, pool *pgxpool.Pool, limit int) ([]TrendPoint, error) {
	rows, err := pool.Query(ctx, `
		SELECT to_char(s.attendance_date, 'DD Mon'),
		       CASE WHEN count(ae.id) > 0 THEN (count(ae.id) FILTER (WHERE ae.status IN ('present', 'late')) * 100.0 / count(ae.id)) ELSE 0 END::float8
		FROM school_attendance.attendance_sessions s
		JOIN school_attendance.attendance_entries ae ON ae.session_id = s.id
		GROUP BY s.attendance_date
		ORDER BY s.attendance_date DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var rev []TrendPoint
	for rows.Next() {
		var p TrendPoint
		if err := rows.Scan(&p.Label, &p.Percent); err != nil {
			return nil, err
		}
		rev = append(rev, p)
	}
	out := make([]TrendPoint, len(rev))
	for i := range rev {
		out[len(rev)-1-i] = rev[i]
	}
	return out, rows.Err()
}

func lowAttendanceStudents(ctx context.Context, pool *pgxpool.Pool) ([]LowAttendanceRow, error) {
	rows, err := pool.Query(ctx, `
		SELECT st.id, st.full_name, COALESCE(b.name || ' (' || b.code || ')', ''),
		       st.guardian_name, st.guardian_phone,
		       count(ae.id)::int AS total_days,
		       count(ae.id) FILTER (WHERE ae.status IN ('present', 'late'))::int AS present_days
		FROM school_attendance.attendance_entries ae
		JOIN school_students.students st ON st.id = ae.student_id
		LEFT JOIN school_students.academic_records ar ON ar.student_id = st.id AND ar.status = 'active'
		LEFT JOIN school_academics.batches b ON b.id = ar.batch_id
		WHERE st.deleted_at IS NULL
		GROUP BY st.id, st.full_name, b.name, b.code, st.guardian_name, st.guardian_phone
		HAVING count(ae.id) >= 3 AND (count(ae.id) FILTER (WHERE ae.status IN ('present', 'late')) * 100.0 / count(ae.id)) < 75.0
		ORDER BY (count(ae.id) FILTER (WHERE ae.status IN ('present', 'late')) * 100.0 / count(ae.id)) ASC
		LIMIT 20`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LowAttendanceRow
	for rows.Next() {
		var r LowAttendanceRow
		if err := rows.Scan(&r.StudentID, &r.FullName, &r.BatchName, &r.GuardianName, &r.GuardianPhone, &r.TotalDays, &r.PresentDays); err != nil {
			return nil, err
		}
		if r.TotalDays > 0 {
			r.Percent = float64(r.PresentDays) * 100.0 / float64(r.TotalDays)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func overallRate(ctx context.Context, pool *pgxpool.Pool) (sessions int, rate float64) {
	_ = pool.QueryRow(ctx, `SELECT count(*)::int FROM school_attendance.attendance_sessions`).Scan(&sessions)
	var total, present int
	_ = pool.QueryRow(ctx, `SELECT count(*)::int, count(*) FILTER (WHERE status IN ('present', 'late'))::int FROM school_attendance.attendance_entries`).Scan(&total, &present)
	if total > 0 {
		rate = float64(present) * 100.0 / float64(total)
	}
	return
}
