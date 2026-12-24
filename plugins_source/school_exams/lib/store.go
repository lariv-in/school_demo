package lib

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	common "github.com/lariv-in/lariv/plugins/school_common/lib"
)

type Exam struct {
	ID              int64
	SemesterID      int64
	SemesterName    string
	Title           string
	DurationSeconds *int
	ExamAt          *time.Time
	MaxMarks        float64
	ExamType        string
	StartDate       *time.Time
	EndDate         *time.Time
	PassingMarks    float64
	IsPublished     bool
	Remarks         string
}

type ExamKPIs struct {
	TotalExams   int
	Published    int
	Drafts       int
	MarksEntered int
	AvgPercent   float64
}

type BatchCompletion struct {
	BatchID  int64
	Entered  int
	Expected int
}

type MarkRow struct {
	StudentID int64
	StudentNo string
	RollNo    string
	FullName  string
	Marks     *float64
	IsAbsent  bool
	Remarks   string
}

type StudentExamSummary struct {
	ExamID        int64
	ExamTitle     string
	CourseCount   int
	TotalObtained float64
	TotalMax      float64
	Percent       float64
	Grade         string
	GradeRemark   string
}

type ReportCardLine struct {
	CourseCode    string
	CourseName    string
	MaxMarks      float64
	PassingMarks  float64
	MarksObtained *float64
	IsAbsent      bool
	Percent       float64
	Grade         string
	Remark        string
	Status        string
}

type ResultMatrixStudent struct {
	StudentID int64
	RollNo    string
	FullName  string
	Scores    map[int64]string
	Total     float64
	MaxTotal  float64
	Percent   float64
	Grade     string
	Passed    bool
	IsTopper  bool
}

func formatMarks(v float64) string { return common.FormatMarksString(v) }

func examTypeLabel(t string) string {
	switch t {
	case "unit_test":
		return "Unit Test"
	case "final":
		return "Final Exam"
	case "practical":
		return "Practical"
	default:
		return "Half-Yearly"
	}
}

func optionalDateTime(raw string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.Parse(layout, raw); err == nil {
			return &t, nil
		}
	}
	return nil, common.ValidationError{Message: "Invalid exam date/time format."}
}

func getExamKPIs(ctx context.Context, pool *pgxpool.Pool) ExamKPIs {
	var k ExamKPIs
	_ = pool.QueryRow(ctx, `
		SELECT count(*)::int,
		       count(*) FILTER (WHERE is_published = true)::int,
		       count(*) FILTER (WHERE is_published = false)::int
		FROM school_exams.exams WHERE deleted_at IS NULL`).Scan(&k.TotalExams, &k.Published, &k.Drafts)
	_ = pool.QueryRow(ctx, `
		SELECT count(em.id)::int,
		       COALESCE(avg(CASE WHEN em.is_absent THEN 0 ELSE em.marks_obtained * 100.0 / NULLIF(e.max_marks, 0) END), 0)::float8
		FROM school_exams.exam_marks em
		JOIN school_exams.exams e ON e.id = em.exam_id
		WHERE e.deleted_at IS NULL`).Scan(&k.MarksEntered, &k.AvgPercent)
	return k
}

func batchMarksCompletion(ctx context.Context, pool *pgxpool.Pool, examID int64) map[int64]BatchCompletion {
	out := map[int64]BatchCompletion{}
	rows, err := pool.Query(ctx, `
		SELECT b.id,
		       (SELECT count(*)::int FROM school_students.academic_records ar JOIN school_students.students st ON st.id = ar.student_id WHERE ar.batch_id = b.id AND ar.status = 'active' AND st.deleted_at IS NULL AND st.status = 'active')
		       * (SELECT count(*)::int FROM school_academics.batch_courses bc WHERE bc.batch_id = b.id) AS expected,
		       (SELECT count(*)::int FROM school_exams.exam_marks em WHERE em.exam_id = $1 AND em.batch_id = b.id) AS entered
		FROM school_academics.batches b
		WHERE b.deleted_at IS NULL`, examID)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var c BatchCompletion
		if err := rows.Scan(&c.BatchID, &c.Expected, &c.Entered); err == nil {
			out[c.BatchID] = c
		}
	}
	return out
}

func listExams(ctx context.Context, pool *pgxpool.Pool, publishedOnly bool, examType, status string) ([]Exam, error) {
	sql := `
		SELECT e.id, e.semester_id, sem.name, e.title, e.duration_seconds, e.exam_at,
		       e.max_marks::float8, e.exam_type, e.start_date, e.end_date,
		       e.passing_marks::float8, e.is_published, e.remarks
		FROM school_exams.exams e
		JOIN school_academics.semesters sem ON sem.id = e.semester_id
		WHERE e.deleted_at IS NULL`
	args := []any{}
	if publishedOnly || status == "published" {
		sql += ` AND e.is_published = true`
	} else if status == "draft" {
		sql += ` AND e.is_published = false`
	}
	if examType != "" {
		args = append(args, examType)
		sql += fmt.Sprintf(` AND e.exam_type = $%d`, len(args))
	}
	sql += ` ORDER BY sem.is_current DESC, COALESCE(e.exam_at, e.start_date::timestamptz) DESC NULLS LAST, e.id DESC`
	rows, err := pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Exam
	for rows.Next() {
		var e Exam
		if err := rows.Scan(&e.ID, &e.SemesterID, &e.SemesterName, &e.Title, &e.DurationSeconds, &e.ExamAt, &e.MaxMarks, &e.ExamType, &e.StartDate, &e.EndDate, &e.PassingMarks, &e.IsPublished, &e.Remarks); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func getExam(ctx context.Context, pool *pgxpool.Pool, id int64) (Exam, error) {
	var e Exam
	err := pool.QueryRow(ctx, `
		SELECT e.id, e.semester_id, sem.name, e.title, e.duration_seconds, e.exam_at,
		       e.max_marks::float8, e.exam_type, e.start_date, e.end_date,
		       e.passing_marks::float8, e.is_published, e.remarks
		FROM school_exams.exams e
		JOIN school_academics.semesters sem ON sem.id = e.semester_id
		WHERE e.id = $1 AND e.deleted_at IS NULL`, id,
	).Scan(&e.ID, &e.SemesterID, &e.SemesterName, &e.Title, &e.DurationSeconds, &e.ExamAt, &e.MaxMarks, &e.ExamType, &e.StartDate, &e.EndDate, &e.PassingMarks, &e.IsPublished, &e.Remarks)
	if errors.Is(err, pgx.ErrNoRows) {
		return Exam{}, common.NotFoundError{Message: "exam not found"}
	}
	return e, err
}

func saveExam(ctx context.Context, pool *pgxpool.Pool, id, semesterID int64, title, examType, startStr, endStr, examAtStr string, durationMinutes int, maxMarks, passingMarks float64, remarks string) (Exam, error) {
	title = strings.TrimSpace(title)
	if semesterID <= 0 || title == "" {
		return Exam{}, common.ValidationError{Message: "Semester and exam title are required."}
	}
	sd, err := common.OptionalDate(startStr)
	if err != nil {
		return Exam{}, err
	}
	ed, err := common.OptionalDate(endStr)
	if err != nil {
		return Exam{}, err
	}
	examAt, err := optionalDateTime(examAtStr)
	if err != nil {
		return Exam{}, err
	}
	var durSec *int
	if durationMinutes > 0 {
		s := durationMinutes * 60
		durSec = &s
	}
	switch examType {
	case "unit_test", "mid_term", "final", "practical":
	default:
		examType = "mid_term"
	}
	if maxMarks <= 0 {
		maxMarks = 100
	}
	if passingMarks < 0 || passingMarks > maxMarks {
		return Exam{}, common.ValidationError{Message: "Passing marks must be between 0 and max marks."}
	}
	now := time.Now().UTC()
	if id == 0 {
		err = pool.QueryRow(ctx, `
			INSERT INTO school_exams.exams (created_at, updated_at, semester_id, title, duration_seconds, exam_at, max_marks, exam_type, start_date, end_date, passing_marks, remarks)
			VALUES ($1, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			RETURNING id`, now, semesterID, title, durSec, examAt, maxMarks, examType, sd, ed, passingMarks, strings.TrimSpace(remarks)).Scan(&id)
	} else {
		_, err = pool.Exec(ctx, `
			UPDATE school_exams.exams
			SET updated_at = $1, semester_id = $2, title = $3, duration_seconds = $4, exam_at = $5, max_marks = $6,
			    exam_type = $7, start_date = $8, end_date = $9, passing_marks = $10, remarks = $11
			WHERE id = $12 AND deleted_at IS NULL`,
			now, semesterID, title, durSec, examAt, maxMarks, examType, sd, ed, passingMarks, strings.TrimSpace(remarks), id)
	}
	if err != nil {
		return Exam{}, err
	}
	return getExam(ctx, pool, id)
}

func softDeleteExam(ctx context.Context, pool *pgxpool.Pool, id int64) error {
	_, err := pool.Exec(ctx, `UPDATE school_exams.exams SET deleted_at = $1, updated_at = $1 WHERE id = $2`, time.Now().UTC(), id)
	return err
}

func togglePublish(ctx context.Context, pool *pgxpool.Pool, id int64) error {
	_, err := pool.Exec(ctx, `UPDATE school_exams.exams SET is_published = NOT is_published, updated_at = $1 WHERE id = $2 AND deleted_at IS NULL`, time.Now().UTC(), id)
	return err
}

func getMarksGrid(ctx context.Context, pool *pgxpool.Pool, examID, batchID, courseID int64) ([]MarkRow, error) {
	rows, err := pool.Query(ctx, `
		SELECT st.id, st.student_no, COALESCE(NULLIF(ar.roll_no, ''), st.roll_no), st.full_name,
		       em.marks_obtained::float8, COALESCE(em.is_absent, false), COALESCE(em.remarks, '')
		FROM school_students.academic_records ar
		JOIN school_students.students st ON st.id = ar.student_id
		LEFT JOIN school_exams.exam_marks em ON em.exam_id = $1 AND em.course_id = $3 AND em.student_id = st.id
		WHERE ar.batch_id = $2 AND ar.status = 'active' AND st.deleted_at IS NULL AND st.status = 'active'
		ORDER BY COALESCE(NULLIF(ar.roll_no, ''), st.roll_no, '9999'), st.full_name ASC`, examID, batchID, courseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MarkRow
	for rows.Next() {
		var r MarkRow
		if err := rows.Scan(&r.StudentID, &r.StudentNo, &r.RollNo, &r.FullName, &r.Marks, &r.IsAbsent, &r.Remarks); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type MarkInput struct {
	StudentID int64
	Marks     *float64
	IsAbsent  bool
	Remarks   string
}

func saveMarks(ctx context.Context, pool *pgxpool.Pool, exam Exam, batchID, courseID, enteredBy int64, items []MarkInput) error {
	now := time.Now().UTC()
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, it := range items {
		if !it.IsAbsent && it.Marks != nil {
			if *it.Marks < 0 || *it.Marks > exam.MaxMarks {
				return common.ValidationError{Message: fmt.Sprintf("Marks must be between 0 and %s.", formatMarks(exam.MaxMarks))}
			}
		}
		var val *float64
		if !it.IsAbsent {
			val = it.Marks
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO school_exams.exam_marks (created_at, updated_at, exam_id, batch_id, course_id, student_id, marks_obtained, is_absent, remarks, entered_by_user_id)
			VALUES ($1, $1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (exam_id, course_id, student_id)
			DO UPDATE SET updated_at = EXCLUDED.updated_at, marks_obtained = EXCLUDED.marks_obtained, is_absent = EXCLUDED.is_absent, remarks = EXCLUDED.remarks, entered_by_user_id = EXCLUDED.entered_by_user_id`,
			now, exam.ID, batchID, courseID, it.StudentID, val, it.IsAbsent, strings.TrimSpace(it.Remarks), enteredBy)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func listStudentExamSummaries(ctx context.Context, pool *pgxpool.Pool, studentID int64, publishedOnly bool) ([]StudentExamSummary, error) {
	sql := `
		SELECT e.id, e.title, count(em.id)::int,
		       COALESCE(sum(CASE WHEN em.is_absent THEN 0 ELSE COALESCE(em.marks_obtained, 0) END), 0)::float8,
		       (count(em.id) * e.max_marks)::float8
		FROM school_exams.exam_marks em
		JOIN school_exams.exams e ON e.id = em.exam_id
		WHERE em.student_id = $1 AND e.deleted_at IS NULL`
	if publishedOnly {
		sql += ` AND e.is_published = true`
	}
	sql += ` GROUP BY e.id, e.title, e.max_marks, e.start_date ORDER BY e.start_date DESC NULLS LAST, e.id DESC`
	rows, err := pool.Query(ctx, sql, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StudentExamSummary
	for rows.Next() {
		var s StudentExamSummary
		if err := rows.Scan(&s.ExamID, &s.ExamTitle, &s.CourseCount, &s.TotalObtained, &s.TotalMax); err != nil {
			return nil, err
		}
		if s.TotalMax > 0 {
			s.Percent = s.TotalObtained * 100.0 / s.TotalMax
		}
		s.Grade, s.GradeRemark = common.ComputeCBSEGrade(s.Percent)
		out = append(out, s)
	}
	return out, rows.Err()
}

func getReportCardLines(ctx context.Context, pool *pgxpool.Pool, exam Exam, studentID int64) ([]ReportCardLine, float64, float64, error) {
	rows, err := pool.Query(ctx, `
		SELECT c.code, c.name, em.marks_obtained::float8, em.is_absent, em.remarks
		FROM school_exams.exam_marks em
		JOIN school_academics.courses c ON c.id = em.course_id
		WHERE em.exam_id = $1 AND em.student_id = $2
		ORDER BY c.name ASC`, exam.ID, studentID)
	if err != nil {
		return nil, 0, 0, err
	}
	defer rows.Close()
	var lines []ReportCardLine
	var totalObt, totalMax float64
	for rows.Next() {
		var l ReportCardLine
		l.MaxMarks = exam.MaxMarks
		l.PassingMarks = exam.PassingMarks
		if err := rows.Scan(&l.CourseCode, &l.CourseName, &l.MarksObtained, &l.IsAbsent, &l.Remark); err != nil {
			return nil, 0, 0, err
		}
		totalMax += exam.MaxMarks
		if l.IsAbsent {
			l.Grade = "AB"
			l.Status = "Absent"
		} else if l.MarksObtained != nil {
			totalObt += *l.MarksObtained
			l.Percent = *l.MarksObtained * 100.0 / exam.MaxMarks
			l.Grade, _ = common.ComputeCBSEGrade(l.Percent)
			if *l.MarksObtained >= exam.PassingMarks {
				l.Status = "Pass"
			} else {
				l.Status = "Fail"
			}
		}
		lines = append(lines, l)
	}
	return lines, totalObt, totalMax, rows.Err()
}

func getBatchRankAndAverage(ctx context.Context, pool *pgxpool.Pool, exam Exam, batchID, studentID int64) (rank int, totalStudents int, batchAvg float64) {
	if batchID <= 0 {
		return 0, 0, 0
	}
	rows, err := pool.Query(ctx, `
		SELECT em.student_id,
		       COALESCE(sum(CASE WHEN em.is_absent THEN 0 ELSE COALESCE(em.marks_obtained, 0) END), 0)::float8,
		       (count(em.id) * $2)::float8
		FROM school_exams.exam_marks em
		WHERE em.exam_id = $1 AND em.batch_id = $3
		GROUP BY em.student_id`, exam.ID, exam.MaxMarks, batchID)
	if err != nil {
		return 0, 0, 0
	}
	defer rows.Close()
	type entry struct {
		id  int64
		pct float64
	}
	var list []entry
	var sum float64
	for rows.Next() {
		var id int64
		var obt, maxT float64
		if err := rows.Scan(&id, &obt, &maxT); err == nil && maxT > 0 {
			pct := obt * 100.0 / maxT
			list = append(list, entry{id: id, pct: pct})
			sum += pct
		}
	}
	if len(list) == 0 {
		return 0, 0, 0
	}
	sort.Slice(list, func(i, j int) bool { return list[i].pct > list[j].pct })
	batchAvg = sum / float64(len(list))
	for i, e := range list {
		if e.id == studentID {
			rank = i + 1
			break
		}
	}
	return rank, len(list), batchAvg
}

func getBatchResultsMatrix(ctx context.Context, pool *pgxpool.Pool, exam Exam, batchID int64) (courses []struct {
	ID   int64
	Code string
	Name string
}, students []ResultMatrixStudent, err error) {
	cRows, err := pool.Query(ctx, `
		SELECT c.id, c.code, c.name
		FROM school_academics.batch_courses bc
		JOIN school_academics.courses c ON c.id = bc.course_id
		WHERE bc.batch_id = $1 AND c.deleted_at IS NULL
		ORDER BY c.name ASC`, batchID)
	if err != nil {
		return nil, nil, err
	}
	defer cRows.Close()
	for cRows.Next() {
		var c struct {
			ID   int64
			Code string
			Name string
		}
		if err := cRows.Scan(&c.ID, &c.Code, &c.Name); err != nil {
			return nil, nil, err
		}
		courses = append(courses, c)
	}
	stRows, err := pool.Query(ctx, `
		SELECT st.id, COALESCE(NULLIF(ar.roll_no, ''), st.roll_no), st.full_name
		FROM school_students.academic_records ar
		JOIN school_students.students st ON st.id = ar.student_id
		WHERE ar.batch_id = $1 AND ar.status = 'active' AND st.deleted_at IS NULL
		ORDER BY COALESCE(NULLIF(ar.roll_no, ''), st.roll_no, '9999'), st.full_name ASC`, batchID)
	if err != nil {
		return nil, nil, err
	}
	defer stRows.Close()
	byID := map[int64]*ResultMatrixStudent{}
	for stRows.Next() {
		var s ResultMatrixStudent
		if err := stRows.Scan(&s.StudentID, &s.RollNo, &s.FullName); err != nil {
			return nil, nil, err
		}
		s.Scores = map[int64]string{}
		s.Passed = true
		students = append(students, s)
	}
	for i := range students {
		byID[students[i].StudentID] = &students[i]
	}
	mRows, err := pool.Query(ctx, `
		SELECT student_id, course_id, marks_obtained::float8, is_absent
		FROM school_exams.exam_marks
		WHERE exam_id = $1 AND batch_id = $2`, exam.ID, batchID)
	if err != nil {
		return nil, nil, err
	}
	defer mRows.Close()
	for mRows.Next() {
		var stID, cID int64
		var marks *float64
		var absent bool
		if err := mRows.Scan(&stID, &cID, &marks, &absent); err != nil {
			return nil, nil, err
		}
		st, ok := byID[stID]
		if !ok {
			continue
		}
		st.MaxTotal += exam.MaxMarks
		if absent {
			st.Scores[cID] = "AB"
			st.Passed = false
		} else if marks != nil {
			st.Scores[cID] = formatMarks(*marks)
			st.Total += *marks
			if *marks < exam.PassingMarks {
				st.Passed = false
			}
		}
	}
	bestPct := 0.0
	for i := range students {
		if students[i].MaxTotal > 0 {
			students[i].Percent = students[i].Total * 100.0 / students[i].MaxTotal
			if students[i].Percent > bestPct {
				bestPct = students[i].Percent
			}
		}
		students[i].Grade, _ = common.ComputeCBSEGrade(students[i].Percent)
	}
	if bestPct > 0 {
		for i := range students {
			if students[i].MaxTotal > 0 && students[i].Percent == bestPct {
				students[i].IsTopper = true
			}
		}
	}
	return courses, students, nil
}
