package lib

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lariv-in/lariv/core"
	common "github.com/lariv-in/lariv/plugins/school_common/lib"
)

type AcademicKPIs struct {
	CurrentSemester  string
	ProgramsCount    int
	BatchesCount     int
	CoursesCount     int
	TeachersCount    int
	TeachersAssigned int
	TimetableSlots   int
	TotalCapacity    int
	TotalEnrolled    int
}

type BatchWithStats struct {
	Batch
	Enrolled int
}

type EnrolledStudentRow struct {
	StudentID  int64
	StudentNo  string
	RollNo     string
	FullName   string
	Status     string
	AttPercent float64
	AttDays    int
}

func formatSemesterCodePrefix(start time.Time) string {
	m := strings.ToUpper(start.Format("January"))
	if len(m) > 4 {
		m = m[:4]
	}
	return fmt.Sprintf("%s%d", m, start.Year())
}

func getAcademicKPIs(ctx context.Context, pool *pgxpool.Pool) AcademicKPIs {
	k := AcademicKPIs{CurrentSemester: "None set"}
	if s, ok, _ := getCurrentSemester(ctx, pool); ok {
		k.CurrentSemester = s.Name
	}
	_ = pool.QueryRow(ctx, `SELECT count(*)::int FROM school_academics.programs WHERE deleted_at IS NULL`).Scan(&k.ProgramsCount)
	_ = pool.QueryRow(ctx, `SELECT count(*)::int, COALESCE(sum(capacity), 0)::int FROM school_academics.batches WHERE deleted_at IS NULL`).Scan(&k.BatchesCount, &k.TotalCapacity)
	_ = pool.QueryRow(ctx, `SELECT count(*)::int FROM school_academics.courses WHERE deleted_at IS NULL`).Scan(&k.CoursesCount)
	_ = pool.QueryRow(ctx, `SELECT count(*)::int FROM school_academics.teachers WHERE deleted_at IS NULL`).Scan(&k.TeachersCount)
	_ = pool.QueryRow(ctx, `SELECT count(DISTINCT teacher_id)::int FROM school_academics.batch_courses WHERE teacher_id IS NOT NULL`).Scan(&k.TeachersAssigned)
	_ = pool.QueryRow(ctx, `SELECT count(*)::int FROM school_academics.timetable_slots`).Scan(&k.TimetableSlots)
	_ = pool.QueryRow(ctx, `
		SELECT count(*)::int FROM school_students.academic_records ar
		JOIN school_students.students st ON st.id = ar.student_id
		WHERE ar.status = 'active' AND st.deleted_at IS NULL AND st.status = 'active'`).Scan(&k.TotalEnrolled)
	return k
}

// ── Programs ──────────────────────────────────────────────────────────────────

func listPrograms(ctx context.Context, pool *pgxpool.Pool) ([]Program, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, name, code, description
		FROM school_academics.programs
		WHERE deleted_at IS NULL
		ORDER BY name ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Program
	for rows.Next() {
		var p Program
		if err := rows.Scan(&p.ID, &p.Name, &p.Code, &p.Description); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func getProgram(ctx context.Context, pool *pgxpool.Pool, id int64) (Program, error) {
	var p Program
	err := pool.QueryRow(ctx, `
		SELECT id, name, code, description
		FROM school_academics.programs
		WHERE id = $1 AND deleted_at IS NULL`, id).Scan(&p.ID, &p.Name, &p.Code, &p.Description)
	if errors.Is(err, pgx.ErrNoRows) {
		return Program{}, common.NotFoundError{Message: "program not found"}
	}
	return p, err
}

func saveProgram(ctx context.Context, pool *pgxpool.Pool, id int64, name, code, description string) (Program, error) {
	name = strings.TrimSpace(name)
	code = strings.ToUpper(strings.TrimSpace(code))
	description = strings.TrimSpace(description)
	if name == "" || code == "" {
		return Program{}, common.ValidationError{Message: "Program name and code are required."}
	}
	now := time.Now().UTC()
	var p Program
	var err error
	if id == 0 {
		err = pool.QueryRow(ctx, `
			INSERT INTO school_academics.programs (created_at, updated_at, name, code, description)
			VALUES ($1, $1, $2, $3, $4)
			RETURNING id, name, code, description`,
			now, name, code, description,
		).Scan(&p.ID, &p.Name, &p.Code, &p.Description)
	} else {
		err = pool.QueryRow(ctx, `
			UPDATE school_academics.programs
			SET updated_at = $1, name = $2, code = $3, description = $4
			WHERE id = $5 AND deleted_at IS NULL
			RETURNING id, name, code, description`,
			now, name, code, description, id,
		).Scan(&p.ID, &p.Name, &p.Code, &p.Description)
	}
	return p, err
}

func softDeleteProgram(ctx context.Context, pool *pgxpool.Pool, id int64) error {
	_, err := pool.Exec(ctx, `UPDATE school_academics.programs SET deleted_at = $1, updated_at = $1 WHERE id = $2`, time.Now().UTC(), id)
	return err
}

// ── Semesters ─────────────────────────────────────────────────────────────────

func listSemesters(ctx context.Context, pool *pgxpool.Pool) ([]Semester, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, name, COALESCE(code, ''), start_at, end_at, is_active, is_current
		FROM school_academics.semesters
		WHERE deleted_at IS NULL
		ORDER BY is_current DESC, is_active DESC, start_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Semester
	for rows.Next() {
		var s Semester
		if err := rows.Scan(&s.ID, &s.Name, &s.Code, &s.StartAt, &s.EndAt, &s.IsActive, &s.IsCurrent); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func getSemester(ctx context.Context, pool *pgxpool.Pool, id int64) (Semester, error) {
	var s Semester
	err := pool.QueryRow(ctx, `
		SELECT id, name, COALESCE(code, ''), start_at, end_at, is_active, is_current
		FROM school_academics.semesters
		WHERE id = $1 AND deleted_at IS NULL`, id).Scan(&s.ID, &s.Name, &s.Code, &s.StartAt, &s.EndAt, &s.IsActive, &s.IsCurrent)
	if errors.Is(err, pgx.ErrNoRows) {
		return Semester{}, common.NotFoundError{Message: "semester not found"}
	}
	return s, err
}

func getCurrentSemester(ctx context.Context, pool *pgxpool.Pool) (Semester, bool, error) {
	var s Semester
	err := pool.QueryRow(ctx, `
		SELECT id, name, COALESCE(code, ''), start_at, end_at, is_active, is_current
		FROM school_academics.semesters
		WHERE deleted_at IS NULL AND is_current = true
		ORDER BY start_at DESC LIMIT 1`).Scan(&s.ID, &s.Name, &s.Code, &s.StartAt, &s.EndAt, &s.IsActive, &s.IsCurrent)
	if errors.Is(err, pgx.ErrNoRows) {
		return Semester{}, false, nil
	}
	return s, err == nil, err
}

func saveSemester(ctx context.Context, pool *pgxpool.Pool, id int64, name, code, startStr, endStr string, isActive, isCurrent bool) (Semester, error) {
	name = strings.TrimSpace(name)
	code = strings.ToUpper(strings.TrimSpace(code))
	if name == "" {
		return Semester{}, common.ValidationError{Message: "Semester name is required."}
	}
	sd, err := common.OptionalDate(startStr)
	if err != nil || sd == nil {
		return Semester{}, common.ValidationError{Message: "Start date is required."}
	}
	ed, err := common.OptionalDate(endStr)
	if err != nil || ed == nil {
		return Semester{}, common.ValidationError{Message: "End date is required."}
	}
	if ed.Before(*sd) {
		return Semester{}, common.ValidationError{Message: "End date must be on or after start date."}
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return Semester{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if code == "" {
		var sameMonth int
		_ = tx.QueryRow(ctx, `
			SELECT count(*)::int FROM school_academics.semesters
			WHERE EXTRACT(MONTH FROM start_at) = $1 AND EXTRACT(YEAR FROM start_at) = $2`,
			int(sd.Month()), sd.Year()).Scan(&sameMonth)
		code = fmt.Sprintf("%s-%d", formatSemesterCodePrefix(*sd), sameMonth+1)
	}
	now := time.Now().UTC()
	if isCurrent {
		if _, err := tx.Exec(ctx, `UPDATE school_academics.semesters SET is_current = false, updated_at = $1 WHERE is_current = true`, now); err != nil {
			return Semester{}, err
		}
	}
	var s Semester
	if id == 0 {
		err = tx.QueryRow(ctx, `
			INSERT INTO school_academics.semesters (created_at, updated_at, name, code, start_at, end_at, is_active, is_current)
			VALUES ($1, $1, $2, $3, $4, $5, $6, $7)
			RETURNING id, name, COALESCE(code, ''), start_at, end_at, is_active, is_current`,
			now, name, code, *sd, *ed, isActive, isCurrent,
		).Scan(&s.ID, &s.Name, &s.Code, &s.StartAt, &s.EndAt, &s.IsActive, &s.IsCurrent)
	} else {
		err = tx.QueryRow(ctx, `
			UPDATE school_academics.semesters
			SET updated_at = $1, name = $2, code = $3, start_at = $4, end_at = $5, is_active = $6, is_current = $7
			WHERE id = $8 AND deleted_at IS NULL
			RETURNING id, name, COALESCE(code, ''), start_at, end_at, is_active, is_current`,
			now, name, code, *sd, *ed, isActive, isCurrent, id,
		).Scan(&s.ID, &s.Name, &s.Code, &s.StartAt, &s.EndAt, &s.IsActive, &s.IsCurrent)
	}
	if err != nil {
		return Semester{}, err
	}
	return s, tx.Commit(ctx)
}

func softDeleteSemester(ctx context.Context, pool *pgxpool.Pool, id int64) error {
	s, err := getSemester(ctx, pool, id)
	if err != nil {
		return err
	}
	if s.IsCurrent {
		return common.ValidationError{Message: "Cannot archive the current active semester. Set another semester as current first."}
	}
	_, err = pool.Exec(ctx, `UPDATE school_academics.semesters SET deleted_at = $1, is_active = false, updated_at = $1 WHERE id = $2`, time.Now().UTC(), id)
	return err
}

func setCurrentSemester(ctx context.Context, pool *pgxpool.Pool, id int64) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	now := time.Now().UTC()
	if _, err := tx.Exec(ctx, `UPDATE school_academics.semesters SET is_current = false, updated_at = $1`, now); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `UPDATE school_academics.semesters SET is_current = true, is_active = true, updated_at = $1 WHERE id = $2 AND deleted_at IS NULL`, now, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return common.NotFoundError{Message: "semester not found"}
	}
	return tx.Commit(ctx)
}

// ── Teachers ──────────────────────────────────────────────────────────────────

func listTeachers(ctx context.Context, pool *pgxpool.Pool, search, sortSpec string) ([]Teacher, error) {
	col, dir := common.ParseSortSpec(sortSpec)
	orderDir := "ASC"
	if dir == "desc" {
		orderDir = "DESC"
	}
	orderSQL := "t.code ASC"
	switch strings.ToLower(col) {
	case "name":
		orderSQL = "u.name " + orderDir + ", t.code ASC"
	case "code":
		orderSQL = "t.code " + orderDir
	case "email":
		orderSQL = "u.email " + orderDir
	}
	sql := `
		SELECT t.id, t.user_id, u.name, u.email, COALESCE(t.profile_photo_id, 0), t.code, t.qualifications
		FROM school_academics.teachers t
		JOIN users.users u ON u.id = t.user_id
		WHERE t.deleted_at IS NULL`
	args := []any{}
	if q := strings.TrimSpace(search); q != "" {
		args = append(args, "%"+strings.ToLower(q)+"%")
		ph := "$" + strconv.Itoa(len(args))
		sql += ` AND (lower(t.code) LIKE ` + ph + ` OR lower(u.name) LIKE ` + ph + ` OR lower(u.email) LIKE ` + ph + `)`
	}
	sql += ` ORDER BY ` + orderSQL
	rows, err := pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Teacher
	for rows.Next() {
		var t Teacher
		if err := rows.Scan(&t.ID, &t.UserID, &t.UserName, &t.UserEmail, &t.ProfilePhotoID, &t.Code, &t.Qualifications); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func getTeacher(ctx context.Context, pool *pgxpool.Pool, id int64) (Teacher, error) {
	var t Teacher
	err := pool.QueryRow(ctx, `
		SELECT t.id, t.user_id, u.name, u.email, COALESCE(t.profile_photo_id, 0), t.code, t.qualifications
		FROM school_academics.teachers t
		JOIN users.users u ON u.id = t.user_id
		WHERE t.id = $1 AND t.deleted_at IS NULL`, id,
	).Scan(&t.ID, &t.UserID, &t.UserName, &t.UserEmail, &t.ProfilePhotoID, &t.Code, &t.Qualifications)
	if errors.Is(err, pgx.ErrNoRows) {
		return Teacher{}, common.NotFoundError{Message: "teacher not found"}
	}
	return t, err
}

func saveTeacher(ctx context.Context, pool *pgxpool.Pool, id, userID int64, code, qualifications string) (Teacher, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	qualifications = strings.TrimSpace(qualifications)
	if userID <= 0 || code == "" {
		return Teacher{}, common.ValidationError{Message: "User account and teacher code are required."}
	}
	now := time.Now().UTC()
	if id == 0 {
		err := pool.QueryRow(ctx, `
			INSERT INTO school_academics.teachers (created_at, updated_at, user_id, code, qualifications)
			VALUES ($1, $1, $2, $3, $4)
			RETURNING id`, now, userID, code, qualifications).Scan(&id)
		if err != nil {
			return Teacher{}, err
		}
	} else {
		tag, err := pool.Exec(ctx, `
			UPDATE school_academics.teachers
			SET updated_at = $1, user_id = $2, code = $3, qualifications = $4
			WHERE id = $5 AND deleted_at IS NULL`, now, userID, code, qualifications, id)
		if err != nil {
			return Teacher{}, err
		}
		if tag.RowsAffected() == 0 {
			return Teacher{}, common.NotFoundError{Message: "teacher not found"}
		}
	}
	return getTeacher(ctx, pool, id)
}

func softDeleteTeacher(ctx context.Context, pool *pgxpool.Pool, id int64) error {
	_, err := pool.Exec(ctx, `UPDATE school_academics.teachers SET deleted_at = $1, updated_at = $1 WHERE id = $2`, time.Now().UTC(), id)
	return err
}

func listTeacherOptions(ctx context.Context, pool *pgxpool.Pool) ([]TeacherOption, error) {
	rows, err := pool.Query(ctx, `
		SELECT t.id, t.code, u.name
		FROM school_academics.teachers t
		JOIN users.users u ON u.id = t.user_id
		WHERE t.deleted_at IS NULL
		ORDER BY u.name ASC, t.code ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TeacherOption
	for rows.Next() {
		var o TeacherOption
		if err := rows.Scan(&o.ID, &o.Code, &o.Name); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func listStaffUserOptions(ctx context.Context, pool *pgxpool.Pool) ([]UserOption, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, name FROM users.users
		WHERE role IN ('teacher', 'principal', 'school_admin')
		ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UserOption
	for rows.Next() {
		var u UserOption
		if err := rows.Scan(&u.ID, &u.Name); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func listTeacherBatches(ctx context.Context, pool *pgxpool.Pool, teacherID int64) ([]Batch, error) {
	rows, err := pool.Query(ctx, `
		SELECT b.id, b.semester_id, sem.name, COALESCE(b.program_id, 0), COALESCE(p.name, ''),
		       b.name, b.code, b.level, b.is_active, b.description,
		       b.grade_level, COALESCE(b.room_number, ''), b.capacity, b.periods_per_day,
		       COALESCE(b.class_teacher_id, 0), COALESCE(tu.name, '')
		FROM school_academics.batches b
		JOIN school_academics.semesters sem ON sem.id = b.semester_id
		LEFT JOIN school_academics.programs p ON p.id = b.program_id
		LEFT JOIN school_academics.teachers ct ON ct.id = b.class_teacher_id
		LEFT JOIN users.users tu ON tu.id = ct.user_id
		WHERE b.deleted_at IS NULL AND (
			b.class_teacher_id = $1
			OR EXISTS (SELECT 1 FROM school_academics.batch_teachers bt WHERE bt.batch_id = b.id AND bt.teacher_id = $1)
		)
		ORDER BY sem.is_current DESC, b.grade_level ASC, b.name ASC`, teacherID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Batch
	for rows.Next() {
		var b Batch
		if err := rows.Scan(&b.ID, &b.SemesterID, &b.SemesterName, &b.ProgramID, &b.ProgramName,
			&b.Name, &b.Code, &b.Level, &b.IsActive, &b.Description,
			&b.GradeLevel, &b.RoomNumber, &b.Capacity, &b.PeriodsPerDay,
			&b.ClassTeacherID, &b.ClassTeacherName); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func listTeacherCourses(ctx context.Context, pool *pgxpool.Pool, teacherID int64) ([]Course, error) {
	rows, err := pool.Query(ctx, `
		SELECT c.id, c.name, c.code, c.level, COALESCE(c.subject, ''), c.is_active, c.description,
		       COALESCE(c.department, ''), c.is_elective, c.max_marks::float8
		FROM school_academics.courses c
		JOIN school_academics.course_teachers ct ON ct.course_id = c.id
		WHERE ct.teacher_id = $1 AND c.deleted_at IS NULL
		ORDER BY c.name ASC`, teacherID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Course
	for rows.Next() {
		var c Course
		if err := rows.Scan(&c.ID, &c.Name, &c.Code, &c.Level, &c.Subject, &c.IsActive, &c.Description, &c.Department, &c.IsElective, &c.MaxMarks); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ── Batches ───────────────────────────────────────────────────────────────────

func listBatches(ctx context.Context, pool *pgxpool.Pool, semesterID int64, search, sortSpec string) ([]BatchWithStats, error) {
	col, dir := common.ParseSortSpec(sortSpec)
	orderDir := "ASC"
	if dir == "desc" {
		orderDir = "DESC"
	}
	orderSQL := "sem.is_current DESC, b.grade_level ASC, b.name ASC, b.code ASC"
	switch strings.ToLower(col) {
	case "name":
		orderSQL = "b.grade_level " + orderDir + ", b.name " + orderDir + ", b.code " + orderDir
	case "room":
		orderSQL = "COALESCE(b.room_number, '') " + orderDir + ", b.grade_level ASC"
	case "capacity":
		orderSQL = "b.capacity " + orderDir + ", b.grade_level ASC"
	case "enrolled":
		orderSQL = "enrolled_count " + orderDir + ", b.grade_level ASC"
	case "teacher":
		orderSQL = "COALESCE(tu.name, '') " + orderDir + ", b.grade_level ASC"
	}
	sql := `
		SELECT b.id, b.semester_id, sem.name, COALESCE(b.program_id, 0), COALESCE(p.name, ''),
		       b.name, b.code, b.level, b.is_active, b.description,
		       b.grade_level, COALESCE(b.room_number, ''), b.capacity, b.periods_per_day,
		       COALESCE(b.class_teacher_id, 0), COALESCE(tu.name, ''),
		       count(st.id)::int AS enrolled_count
		FROM school_academics.batches b
		JOIN school_academics.semesters sem ON sem.id = b.semester_id
		LEFT JOIN school_academics.programs p ON p.id = b.program_id
		LEFT JOIN school_academics.teachers ct ON ct.id = b.class_teacher_id
		LEFT JOIN users.users tu ON tu.id = ct.user_id
		LEFT JOIN school_students.academic_records ar ON ar.batch_id = b.id AND ar.status = 'active'
		LEFT JOIN school_students.students st ON st.id = ar.student_id AND st.deleted_at IS NULL AND st.status = 'active'
		WHERE b.deleted_at IS NULL`
	args := []any{}
	if semesterID > 0 {
		args = append(args, semesterID)
		sql += ` AND b.semester_id = $` + strconv.Itoa(len(args))
	}
	if q := strings.TrimSpace(search); q != "" {
		args = append(args, "%"+strings.ToLower(q)+"%")
		ph := "$" + strconv.Itoa(len(args))
		sql += ` AND (lower(b.name) LIKE ` + ph + ` OR lower(b.code) LIKE ` + ph + ` OR lower(b.level) LIKE ` + ph + ` OR lower(COALESCE(b.room_number, '')) LIKE ` + ph + ` OR lower(COALESCE(tu.name, '')) LIKE ` + ph + `)`
	}
	sql += ` GROUP BY b.id, sem.name, sem.is_current, p.name, tu.name ORDER BY ` + orderSQL
	rows, err := pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BatchWithStats
	for rows.Next() {
		var b BatchWithStats
		if err := rows.Scan(&b.ID, &b.SemesterID, &b.SemesterName, &b.ProgramID, &b.ProgramName,
			&b.Name, &b.Code, &b.Level, &b.IsActive, &b.Description,
			&b.GradeLevel, &b.RoomNumber, &b.Capacity, &b.PeriodsPerDay,
			&b.ClassTeacherID, &b.ClassTeacherName, &b.Enrolled); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func getBatch(ctx context.Context, pool *pgxpool.Pool, id int64) (Batch, error) {
	var b Batch
	err := pool.QueryRow(ctx, `
		SELECT b.id, b.semester_id, sem.name, COALESCE(b.program_id, 0), COALESCE(p.name, ''),
		       b.name, b.code, b.level, b.is_active, b.description,
		       b.grade_level, COALESCE(b.room_number, ''), b.capacity, b.periods_per_day,
		       COALESCE(b.class_teacher_id, 0), COALESCE(tu.name, '')
		FROM school_academics.batches b
		JOIN school_academics.semesters sem ON sem.id = b.semester_id
		LEFT JOIN school_academics.programs p ON p.id = b.program_id
		LEFT JOIN school_academics.teachers ct ON ct.id = b.class_teacher_id
		LEFT JOIN users.users tu ON tu.id = ct.user_id
		WHERE b.id = $1 AND b.deleted_at IS NULL`, id,
	).Scan(&b.ID, &b.SemesterID, &b.SemesterName, &b.ProgramID, &b.ProgramName,
		&b.Name, &b.Code, &b.Level, &b.IsActive, &b.Description,
		&b.GradeLevel, &b.RoomNumber, &b.Capacity, &b.PeriodsPerDay,
		&b.ClassTeacherID, &b.ClassTeacherName)
	if errors.Is(err, pgx.ErrNoRows) {
		return Batch{}, common.NotFoundError{Message: "batch not found"}
	}
	return b, err
}

func listBatchEnrolledStudents(ctx context.Context, pool *pgxpool.Pool, batchID int64) ([]EnrolledStudentRow, error) {
	rows, err := pool.Query(ctx, `
		SELECT st.id, st.student_no, COALESCE(NULLIF(ar.roll_no, ''), st.roll_no), st.full_name, st.status,
		       count(ae.id)::int AS att_days,
		       count(ae.id) FILTER (WHERE ae.status IN ('present', 'late'))::int AS att_present
		FROM school_students.academic_records ar
		JOIN school_students.students st ON st.id = ar.student_id
		LEFT JOIN school_attendance.attendance_entries ae ON ae.student_id = st.id
		WHERE ar.batch_id = $1 AND ar.status = 'active' AND st.deleted_at IS NULL
		GROUP BY st.id, st.student_no, ar.roll_no, st.roll_no, st.full_name, st.status
		ORDER BY COALESCE(NULLIF(ar.roll_no, ''), st.roll_no, '9999'), st.full_name ASC`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EnrolledStudentRow
	for rows.Next() {
		var r EnrolledStudentRow
		var present int
		if err := rows.Scan(&r.StudentID, &r.StudentNo, &r.RollNo, &r.FullName, &r.Status, &r.AttDays, &present); err != nil {
			return nil, err
		}
		if r.AttDays > 0 {
			r.AttPercent = float64(present) * 100.0 / float64(r.AttDays)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func saveBatch(ctx context.Context, pool *pgxpool.Pool, id, semesterID int64, programID *int64, gradeLevel int, name, code, level, description, room string, capacity, periodsPerDay int, isActive bool, classTeacherID *int64) (Batch, error) {
	name = strings.TrimSpace(name)
	code = strings.ToUpper(strings.TrimSpace(code))
	level = strings.TrimSpace(level)
	description = strings.TrimSpace(description)
	if semesterID <= 0 || name == "" || code == "" {
		return Batch{}, common.ValidationError{Message: "Semester, batch name, and batch code are required."}
	}
	if capacity <= 0 {
		capacity = 40
	}
	if periodsPerDay == 0 {
		periodsPerDay = DefaultPeriodsPerDay
	}
	if periodsPerDay < MinPeriodsPerDay || periodsPerDay > MaxPeriodsPerDay {
		return Batch{}, common.ValidationError{Message: fmt.Sprintf("Periods per day must be between %d and %d.", MinPeriodsPerDay, MaxPeriodsPerDay)}
	}
	now := time.Now().UTC()
	if id == 0 {
		err := pool.QueryRow(ctx, `
			INSERT INTO school_academics.batches (created_at, updated_at, semester_id, program_id, name, code, level, is_active, description, grade_level, room_number, capacity, periods_per_day, class_teacher_id)
			VALUES ($1, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
			RETURNING id`,
			now, semesterID, programID, name, code, level, isActive, description, gradeLevel, common.OptionalString(room), capacity, periodsPerDay, classTeacherID,
		).Scan(&id)
		if err != nil {
			return Batch{}, err
		}
	} else {
		tag, err := pool.Exec(ctx, `
			UPDATE school_academics.batches
			SET updated_at = $1, semester_id = $2, program_id = $3, name = $4, code = $5, level = $6,
			    is_active = $7, description = $8, grade_level = $9, room_number = $10, capacity = $11,
			    periods_per_day = $12, class_teacher_id = $13
			WHERE id = $14 AND deleted_at IS NULL`,
			now, semesterID, programID, name, code, level, isActive, description, gradeLevel, common.OptionalString(room), capacity, periodsPerDay, classTeacherID, id,
		)
		if err != nil {
			return Batch{}, err
		}
		if tag.RowsAffected() == 0 {
			return Batch{}, common.NotFoundError{Message: "batch not found"}
		}
	}
	if classTeacherID != nil && *classTeacherID > 0 {
		_, _ = pool.Exec(ctx, `INSERT INTO school_academics.batch_teachers (batch_id, teacher_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, id, *classTeacherID)
	}
	return getBatch(ctx, pool, id)
}

func softDeleteBatch(ctx context.Context, pool *pgxpool.Pool, id int64) error {
	_, err := pool.Exec(ctx, `UPDATE school_academics.batches SET deleted_at = $1, is_active = false, updated_at = $1 WHERE id = $2`, time.Now().UTC(), id)
	return err
}

func listBatchTeachers(ctx context.Context, pool *pgxpool.Pool, batchID int64) ([]BatchTeacher, error) {
	rows, err := pool.Query(ctx, `
		SELECT bt.batch_id, t.id, t.code, u.name, t.qualifications
		FROM school_academics.batch_teachers bt
		JOIN school_academics.teachers t ON t.id = bt.teacher_id
		JOIN users.users u ON u.id = t.user_id
		WHERE bt.batch_id = $1 AND t.deleted_at IS NULL
		ORDER BY u.name ASC`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BatchTeacher
	for rows.Next() {
		var item BatchTeacher
		if err := rows.Scan(&item.BatchID, &item.TeacherID, &item.TeacherCode, &item.TeacherName, &item.Qualifications); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func addBatchTeacher(ctx context.Context, pool *pgxpool.Pool, batchID, teacherID int64) error {
	if batchID <= 0 || teacherID <= 0 {
		return common.ValidationError{Message: "Batch and teacher are required."}
	}
	_, err := pool.Exec(ctx, `INSERT INTO school_academics.batch_teachers (batch_id, teacher_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, batchID, teacherID)
	return err
}

func removeBatchTeacher(ctx context.Context, pool *pgxpool.Pool, batchID, teacherID int64) error {
	_, err := pool.Exec(ctx, `DELETE FROM school_academics.batch_teachers WHERE batch_id = $1 AND teacher_id = $2`, batchID, teacherID)
	return err
}

// ── Courses ───────────────────────────────────────────────────────────────────

func listCourses(ctx context.Context, pool *pgxpool.Pool, search, dept, kind, sortSpec string) ([]Course, error) {
	col, dir := common.ParseSortSpec(sortSpec)
	orderDir := "ASC"
	if dir == "desc" {
		orderDir = "DESC"
	}
	orderSQL := "department ASC NULLS LAST, name ASC"
	switch strings.ToLower(col) {
	case "code":
		orderSQL = "code " + orderDir
	case "name":
		orderSQL = "name " + orderDir
	case "department":
		orderSQL = "COALESCE(department, '') " + orderDir + ", name ASC"
	case "max_marks":
		orderSQL = "max_marks " + orderDir + ", name ASC"
	}
	conds := []string{"deleted_at IS NULL"}
	args := []any{}
	add := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	if q := strings.TrimSpace(search); q != "" {
		ph := add("%" + strings.ToLower(q) + "%")
		conds = append(conds, "(lower(name) LIKE "+ph+" OR lower(code) LIKE "+ph+" OR lower(COALESCE(department, '')) LIKE "+ph+" OR lower(COALESCE(subject, '')) LIKE "+ph+")")
	}
	if d := strings.TrimSpace(dept); d != "" {
		conds = append(conds, "lower(COALESCE(department, '')) = lower("+add(d)+")")
	}
	if kind == "elective" {
		conds = append(conds, "is_elective = true")
	} else if kind == "core" {
		conds = append(conds, "is_elective = false")
	}
	sql := `SELECT id, name, code, level, COALESCE(subject, ''), is_active, description, COALESCE(department, ''), is_elective, max_marks::float8
		FROM school_academics.courses WHERE ` + strings.Join(conds, " AND ") + ` ORDER BY ` + orderSQL
	rows, err := pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Course
	for rows.Next() {
		var c Course
		if err := rows.Scan(&c.ID, &c.Name, &c.Code, &c.Level, &c.Subject, &c.IsActive, &c.Description, &c.Department, &c.IsElective, &c.MaxMarks); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func getCourse(ctx context.Context, pool *pgxpool.Pool, id int64) (Course, error) {
	var c Course
	err := pool.QueryRow(ctx, `
		SELECT id, name, code, level, COALESCE(subject, ''), is_active, description, COALESCE(department, ''), is_elective, max_marks::float8
		FROM school_academics.courses
		WHERE id = $1 AND deleted_at IS NULL`, id).Scan(&c.ID, &c.Name, &c.Code, &c.Level, &c.Subject, &c.IsActive, &c.Description, &c.Department, &c.IsElective, &c.MaxMarks)
	if errors.Is(err, pgx.ErrNoRows) {
		return Course{}, common.NotFoundError{Message: "course not found"}
	}
	return c, err
}

func saveCourse(ctx context.Context, pool *pgxpool.Pool, id int64, code, name, level, subject, dept, description string, isActive, elective bool, maxMarks float64) (Course, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	name = strings.TrimSpace(name)
	level = strings.TrimSpace(level)
	description = strings.TrimSpace(description)
	if code == "" || name == "" {
		return Course{}, common.ValidationError{Message: "Course code and name are required."}
	}
	if maxMarks <= 0 {
		maxMarks = 100
	}
	now := time.Now().UTC()
	var c Course
	var err error
	if id == 0 {
		err = pool.QueryRow(ctx, `
			INSERT INTO school_academics.courses (created_at, updated_at, code, name, level, subject, is_active, description, department, is_elective, max_marks)
			VALUES ($1, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING id, name, code, level, COALESCE(subject, ''), is_active, description, COALESCE(department, ''), is_elective, max_marks::float8`,
			now, code, name, level, common.OptionalString(subject), isActive, description, common.OptionalString(dept), elective, maxMarks,
		).Scan(&c.ID, &c.Name, &c.Code, &c.Level, &c.Subject, &c.IsActive, &c.Description, &c.Department, &c.IsElective, &c.MaxMarks)
	} else {
		err = pool.QueryRow(ctx, `
			UPDATE school_academics.courses
			SET updated_at = $1, code = $2, name = $3, level = $4, subject = $5, is_active = $6,
			    description = $7, department = $8, is_elective = $9, max_marks = $10
			WHERE id = $11 AND deleted_at IS NULL
			RETURNING id, name, code, level, COALESCE(subject, ''), is_active, description, COALESCE(department, ''), is_elective, max_marks::float8`,
			now, code, name, level, common.OptionalString(subject), isActive, description, common.OptionalString(dept), elective, maxMarks, id,
		).Scan(&c.ID, &c.Name, &c.Code, &c.Level, &c.Subject, &c.IsActive, &c.Description, &c.Department, &c.IsElective, &c.MaxMarks)
	}
	return c, err
}

func softDeleteCourse(ctx context.Context, pool *pgxpool.Pool, id int64) error {
	_, err := pool.Exec(ctx, `UPDATE school_academics.courses SET deleted_at = $1, is_active = false, updated_at = $1 WHERE id = $2`, time.Now().UTC(), id)
	return err
}

func listDepartments(ctx context.Context, pool *pgxpool.Pool) []string {
	rows, err := pool.Query(ctx, `SELECT DISTINCT department FROM school_academics.courses WHERE deleted_at IS NULL AND department IS NOT NULL AND department <> '' ORDER BY department ASC`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err == nil {
			out = append(out, d)
		}
	}
	return out
}

func listCourseTeachers(ctx context.Context, pool *pgxpool.Pool, courseID int64) ([]CourseTeacher, error) {
	rows, err := pool.Query(ctx, `
		SELECT ct.course_id, t.id, t.code, u.name
		FROM school_academics.course_teachers ct
		JOIN school_academics.teachers t ON t.id = ct.teacher_id
		JOIN users.users u ON u.id = t.user_id
		WHERE ct.course_id = $1 AND t.deleted_at IS NULL
		ORDER BY u.name ASC`, courseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CourseTeacher
	for rows.Next() {
		var item CourseTeacher
		if err := rows.Scan(&item.CourseID, &item.TeacherID, &item.TeacherCode, &item.TeacherName); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func addCourseTeacher(ctx context.Context, pool *pgxpool.Pool, courseID, teacherID int64) error {
	if courseID <= 0 || teacherID <= 0 {
		return common.ValidationError{Message: "Course and teacher are required."}
	}
	_, err := pool.Exec(ctx, `INSERT INTO school_academics.course_teachers (course_id, teacher_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, courseID, teacherID)
	return err
}

func removeCourseTeacher(ctx context.Context, pool *pgxpool.Pool, courseID, teacherID int64) error {
	_, err := pool.Exec(ctx, `DELETE FROM school_academics.course_teachers WHERE course_id = $1 AND teacher_id = $2`, courseID, teacherID)
	return err
}

// ── Batch Courses & Timetable ─────────────────────────────────────────────────

func listBatchCourses(ctx context.Context, pool *pgxpool.Pool, batchID int64) ([]BatchCourse, error) {
	rows, err := pool.Query(ctx, `
		SELECT bc.id, bc.batch_id, bc.course_id, c.code, c.name, c.max_marks::float8,
		       COALESCE(bc.teacher_id, 0), COALESCE(u.name, ''), bc.periods_per_week
		FROM school_academics.batch_courses bc
		JOIN school_academics.courses c ON c.id = bc.course_id
		LEFT JOIN school_academics.teachers t ON t.id = bc.teacher_id
		LEFT JOIN users.users u ON u.id = t.user_id
		WHERE bc.batch_id = $1 AND c.deleted_at IS NULL
		ORDER BY c.name ASC`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BatchCourse
	for rows.Next() {
		var item BatchCourse
		if err := rows.Scan(&item.ID, &item.BatchID, &item.CourseID, &item.CourseCode, &item.CourseName, &item.MaxMarks, &item.TeacherID, &item.TeacherName, &item.PeriodsPerWeek); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func addBatchCourse(ctx context.Context, pool *pgxpool.Pool, batchID, courseID int64, teacherID *int64, periods int) error {
	if batchID <= 0 || courseID <= 0 {
		return common.ValidationError{Message: "Batch and course are required."}
	}
	if periods <= 0 {
		periods = 5
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO school_academics.batch_courses (created_at, batch_id, course_id, teacher_id, periods_per_week)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (batch_id, course_id)
		DO UPDATE SET teacher_id = EXCLUDED.teacher_id, periods_per_week = EXCLUDED.periods_per_week`,
		time.Now().UTC(), batchID, courseID, teacherID, periods); err != nil {
		return err
	}
	if teacherID != nil && *teacherID > 0 {
		_, _ = pool.Exec(ctx, `INSERT INTO school_academics.course_teachers (course_id, teacher_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, courseID, *teacherID)
		_, _ = pool.Exec(ctx, `INSERT INTO school_academics.batch_teachers (batch_id, teacher_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, batchID, *teacherID)
	}
	return nil
}

func removeBatchCourse(ctx context.Context, pool *pgxpool.Pool, id int64) error {
	_, err := pool.Exec(ctx, `DELETE FROM school_academics.batch_courses WHERE id = $1`, id)
	return err
}

func listTimetable(ctx context.Context, pool *pgxpool.Pool, batchID int64) ([]TimetableSlot, error) {
	rows, err := pool.Query(ctx, `
		SELECT ts.id, ts.batch_id, COALESCE(ts.course_id, 0), COALESCE(c.code, ''), COALESCE(c.name, ''),
		       COALESCE(ts.teacher_id, 0), COALESCE(u.name, ''), ts.day_of_week, ts.period_no,
		       to_char(ts.start_time, 'HH24:MI'), to_char(ts.end_time, 'HH24:MI'), COALESCE(ts.room_number, '')
		FROM school_academics.timetable_slots ts
		LEFT JOIN school_academics.courses c ON c.id = ts.course_id
		LEFT JOIN school_academics.teachers t ON t.id = ts.teacher_id
		LEFT JOIN users.users u ON u.id = t.user_id
		WHERE ts.batch_id = $1
		ORDER BY ts.day_of_week ASC, ts.period_no ASC`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TimetableSlot
	for rows.Next() {
		var slot TimetableSlot
		if err := rows.Scan(&slot.ID, &slot.BatchID, &slot.CourseID, &slot.CourseCode, &slot.CourseName, &slot.TeacherID, &slot.TeacherName, &slot.DayOfWeek, &slot.PeriodNo, &slot.StartTime, &slot.EndTime, &slot.RoomNumber); err != nil {
			return nil, err
		}
		out = append(out, slot)
	}
	return out, rows.Err()
}

func upsertTimetableSlot(ctx context.Context, pool *pgxpool.Pool, batchID int64, day, period int, courseID, teacherID *int64, startTime, endTime, room string) error {
	if day < 1 || day > 7 || period < MinPeriodsPerDay || period > MaxPeriodsPerDay {
		return common.ValidationError{Message: fmt.Sprintf("Day must be 1–7 and period must be %d–%d.", MinPeriodsPerDay, MaxPeriodsPerDay)}
	}
	if strings.TrimSpace(startTime) == "" {
		startTime = "08:00"
	}
	if strings.TrimSpace(endTime) == "" {
		endTime = "08:45"
	}
	now := time.Now().UTC()
	_, err := pool.Exec(ctx, `
		INSERT INTO school_academics.timetable_slots (created_at, updated_at, batch_id, course_id, teacher_id, day_of_week, period_no, start_time, end_time, room_number)
		VALUES ($1, $1, $2, $3, $4, $5, $6, $7::time, $8::time, $9)
		ON CONFLICT (batch_id, day_of_week, period_no)
		DO UPDATE SET updated_at = EXCLUDED.updated_at, course_id = EXCLUDED.course_id, teacher_id = EXCLUDED.teacher_id,
		              start_time = EXCLUDED.start_time, end_time = EXCLUDED.end_time, room_number = EXCLUDED.room_number`,
		now, batchID, courseID, teacherID, day, period, startTime, endTime, common.OptionalString(room))
	return err
}

func deleteTimetableSlot(ctx context.Context, pool *pgxpool.Pool, batchID int64, day, period int) error {
	_, err := pool.Exec(ctx, `DELETE FROM school_academics.timetable_slots WHERE batch_id = $1 AND day_of_week = $2 AND period_no = $3`, batchID, day, period)
	return err
}

// ── Bus Services ──────────────────────────────────────────────────────────────

func currentSemesterService(app *core.App) CurrentSemesterFunc {
	return func(ctx context.Context) (SemesterSummary, bool, error) {
		pool, err := common.PoolFromApp(app)
		if err != nil {
			return SemesterSummary{}, false, err
		}
		s, ok, err := getCurrentSemester(ctx, pool)
		if err != nil || !ok {
			return SemesterSummary{}, ok, err
		}
		return SemesterSummary{ID: s.ID, Name: s.Name, Code: s.Code, IsActive: s.IsActive, IsCurrent: s.IsCurrent}, true, nil
	}
}

func listBatchesService(app *core.App) ListBatchesFunc {
	return func(ctx context.Context) ([]BatchSummary, error) {
		pool, err := common.PoolFromApp(app)
		if err != nil {
			return nil, err
		}
		batches, err := listBatches(ctx, pool, 0, "", "")
		if err != nil {
			return nil, err
		}
		out := make([]BatchSummary, 0, len(batches))
		for _, b := range batches {
			out = append(out, BatchSummary{
				ID: b.ID, SemesterID: b.SemesterID, SemesterName: b.SemesterName,
				ProgramID: b.ProgramID, ProgramName: b.ProgramName,
				Name: b.Name, Code: b.Code, Level: b.Level,
				DisplayName: b.DisplayName(), GradeLevel: b.GradeLevel,
				RoomNumber: b.RoomNumber, Capacity: b.Capacity,
				ClassTeacherID: b.ClassTeacherID, ClassTeacherName: b.ClassTeacherName,
			})
		}
		return out, nil
	}
}

func getBatchService(app *core.App) GetBatchFunc {
	return func(ctx context.Context, id int64) (BatchSummary, bool, error) {
		pool, err := common.PoolFromApp(app)
		if err != nil {
			return BatchSummary{}, false, err
		}
		b, err := getBatch(ctx, pool, id)
		if err != nil {
			var nf common.NotFoundError
			if errors.As(err, &nf) {
				return BatchSummary{}, false, nil
			}
			return BatchSummary{}, false, err
		}
		return BatchSummary{
			ID: b.ID, SemesterID: b.SemesterID, SemesterName: b.SemesterName,
			ProgramID: b.ProgramID, ProgramName: b.ProgramName,
			Name: b.Name, Code: b.Code, Level: b.Level,
			DisplayName: b.DisplayName(), GradeLevel: b.GradeLevel,
			RoomNumber: b.RoomNumber, Capacity: b.Capacity,
			ClassTeacherID: b.ClassTeacherID, ClassTeacherName: b.ClassTeacherName,
		}, true, nil
	}
}

func listBatchCoursesService(app *core.App) ListBatchCoursesFunc {
	return func(ctx context.Context, batchID int64) ([]BatchCourseSummary, error) {
		pool, err := common.PoolFromApp(app)
		if err != nil {
			return nil, err
		}
		items, err := listBatchCourses(ctx, pool, batchID)
		if err != nil {
			return nil, err
		}
		out := make([]BatchCourseSummary, 0, len(items))
		for _, it := range items {
			out = append(out, BatchCourseSummary{
				ID: it.ID, BatchID: it.BatchID, CourseID: it.CourseID,
				CourseCode: it.CourseCode, CourseName: it.CourseName, MaxMarks: it.MaxMarks,
				TeacherID: it.TeacherID, TeacherName: it.TeacherName,
			})
		}
		return out, nil
	}
}
