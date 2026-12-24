package lib

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *seedState) seedAttendanceAndExams(ctx context.Context) error {
	var pastDates []time.Time
	for d := time.Now().AddDate(0, 0, -1); len(pastDates) < 14; d = d.AddDate(0, 0, -1) {
		if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
			continue
		}
		pastDates = append(pastDates, d)
	}
	teacherUserID := s.usersByEmail["meera.sharma@aravallischool.edu.in"]
	today := time.Now()
	for _, bKey := range []string{"1A", "5A", "8A", "10A", "10B", "12S"} {
		dates := append([]time.Time(nil), pastDates...)
		if bKey == "10A" || bKey == "10B" || bKey == "12S" {
			dates = append([]time.Time{today}, dates...)
		}
		batchID := s.batchesByCode[bKey]
		rows, err := s.pool.Query(ctx, `
			SELECT student_id FROM school_students.academic_records
			WHERE batch_id = $1 AND status = 'active' ORDER BY roll_no ASC`, batchID)
		if err != nil {
			return err
		}
		var studentIDs []int64
		for rows.Next() {
			var sid int64
			if err := rows.Scan(&sid); err == nil {
				studentIDs = append(studentIDs, sid)
			}
		}
		rows.Close()
		for di, d := range dates {
			dateStr := d.Format("2006-01-02")
			var sessionID int64
			err := s.pool.QueryRow(ctx, `
				SELECT id FROM school_attendance.attendance_sessions
				WHERE batch_id = $1 AND attendance_date = $2::date`, batchID, dateStr).Scan(&sessionID)
			if errors.Is(err, pgx.ErrNoRows) {
				if err := s.pool.QueryRow(ctx, `
					INSERT INTO school_attendance.attendance_sessions (created_at, updated_at, batch_id, attendance_date, taken_by_user_id, remarks)
					VALUES ($1, $1, $2, $3::date, $4, 'Daily register') RETURNING id`,
					s.now, batchID, dateStr, teacherUserID).Scan(&sessionID); err != nil {
					return err
				}
				s.stats.AttendanceSessions++
			} else if err != nil {
				return err
			}
			for si, sid := range studentIDs {
				status := "present"
				if bKey == "10A" && si == 4 && di%2 == 0 {
					status = "absent"
				} else if (di+si)%19 == 0 {
					status = "absent"
				} else if (di+si)%17 == 0 {
					status = "late"
				} else if (di+si)%29 == 0 {
					status = "excused"
				}
				if _, err := s.pool.Exec(ctx, `
					INSERT INTO school_attendance.attendance_entries (created_at, updated_at, session_id, student_id, status, note)
					VALUES ($1, $1, $2, $3, $4, '')
					ON CONFLICT (session_id, student_id) DO NOTHING`,
					s.now, sessionID, sid, status); err != nil {
					return err
				}
			}
		}
	}

	// Exams
	exams := []struct {
		title, typ, start, end, examAt string
		durSec                         int
		maxM, passM                    float64
		published                      bool
	}{
		{"Unit Test 1", "unit_test", "2026-07-13", "2026-07-18", "2026-07-13T09:00:00Z", 3600, 25, 9, true},
		{"Half-Yearly Examination", "mid_term", "2026-09-14", "2026-09-25", "2026-09-14T09:00:00Z", 10800, 100, 33, true},
		{"Annual Examination", "final", "2027-02-15", "2027-03-02", "2027-02-15T09:00:00Z", 10800, 100, 33, false},
	}
	examIDs := map[string]int64{}
	for _, ex := range exams {
		var id int64
		err := s.pool.QueryRow(ctx, `
			SELECT id FROM school_exams.exams WHERE semester_id = $1 AND lower(title) = lower($2) AND deleted_at IS NULL`,
			s.semesterID, ex.title).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			if err := s.pool.QueryRow(ctx, `
				INSERT INTO school_exams.exams (created_at, updated_at, semester_id, title, duration_seconds, exam_at, max_marks, exam_type, start_date, end_date, passing_marks, is_published, remarks)
				VALUES ($1, $1, $2, $3, $4, $5::timestamptz, $6, $7, $8::date, $9::date, $10, $11, '') RETURNING id`,
				s.now, s.semesterID, ex.title, ex.durSec, ex.examAt, ex.maxM, ex.typ, ex.start, ex.end, ex.passM, ex.published).Scan(&id); err != nil {
				return err
			}
			s.stats.Exams++
		} else if err != nil {
			return err
		}
		examIDs[ex.title] = id
	}

	// Populate marks for Unit Test 1 and Half-Yearly in 10A, 10B, and 12S
	for _, exTitle := range []string{"Unit Test 1", "Half-Yearly Examination"} {
		eid := examIDs[exTitle]
		maxM := 100.0
		if exTitle == "Unit Test 1" {
			maxM = 25.0
		}
		for _, bKey := range []string{"10A", "10B", "12S"} {
			batchID := s.batchesByCode[bKey]
			courseCodes := []string{"ENG", "MATH", "SCI", "SST", "CS"}
			if bKey == "12S" {
				courseCodes = []string{"ENG", "PHY", "CHEM", "MATH", "CS"}
			}
			rows, err := s.pool.Query(ctx, `
				SELECT student_id FROM school_students.academic_records
				WHERE batch_id = $1 AND status = 'active' ORDER BY roll_no ASC`, batchID)
			if err != nil {
				return err
			}
			var studentIDs []int64
			for rows.Next() {
				var sid int64
				if err := rows.Scan(&sid); err == nil {
					studentIDs = append(studentIDs, sid)
				}
			}
			rows.Close()
			for si, sid := range studentIDs {
				for cIdx, code := range courseCodes {
					courseID := s.coursesByCode[code]
					basePct := 62 + ((si*13 + cIdx*7) % 34)
					score := float64(int(maxM*float64(basePct)/100.0*2)) / 2.0
					absent := bKey == "10A" && si == 4 && cIdx == 4 && exTitle == "Half-Yearly Examination"
					var m *float64
					if !absent {
						m = &score
					}
					tag, err := s.pool.Exec(ctx, `
						INSERT INTO school_exams.exam_marks (created_at, updated_at, exam_id, batch_id, course_id, student_id, marks_obtained, is_absent, remarks, entered_by_user_id)
						VALUES ($1, $1, $2, $3, $4, $5, $6, $7, '', $8)
						ON CONFLICT (exam_id, course_id, student_id) DO NOTHING`,
						s.now, eid, batchID, courseID, sid, m, absent, teacherUserID)
					if err != nil {
						return err
					}
					if tag.RowsAffected() > 0 {
						s.stats.Marks++
					}
				}
			}
		}
	}
	return nil
}
