package lib

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (s *seedState) seedAcademics(ctx context.Context) error {
	// Programs
	programs := []struct{ code, name, desc string }{
		{"PRI", "Primary Wing", "Classes I to V foundational CBSE program"},
		{"MID", "Middle Wing", "Classes VI to VIII preparatory program"},
		{"SEC", "Secondary Wing", "Classes IX to X board foundation program"},
		{"SRSEC", "Senior Secondary", "Classes XI to XII Science & Humanities program"},
	}
	for _, p := range programs {
		var id int64
		err := s.pool.QueryRow(ctx, `SELECT id FROM school_academics.programs WHERE code = $1`, p.code).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			if err := s.pool.QueryRow(ctx, `
				INSERT INTO school_academics.programs (created_at, updated_at, name, code, description)
				VALUES ($1, $1, $2, $3, $4) RETURNING id`,
				s.now, p.name, p.code, p.desc).Scan(&id); err != nil {
				return err
			}
			s.stats.Programs++
		} else if err != nil {
			return err
		}
		s.programsByCode[p.code] = id
	}

	// Semester 2026-27
	err := s.pool.QueryRow(ctx, `SELECT id FROM school_academics.semesters WHERE code = 'APRI2026-1' OR name = '2026-27' LIMIT 1`).Scan(&s.semesterID)
	if errors.Is(err, pgx.ErrNoRows) {
		if err := s.pool.QueryRow(ctx, `
			INSERT INTO school_academics.semesters (created_at, updated_at, name, code, start_at, end_at, is_active, is_current)
			VALUES ($1, $1, '2026-27', 'APRI2026-1', '2026-04-01T00:00:00Z', '2027-03-31T23:59:59Z', true, true)
			RETURNING id`, s.now).Scan(&s.semesterID); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	// Teachers (1:1 linked to staff user accounts)
	teacherSpecs := []struct{ email, code, qual string }{
		{"meera.sharma@aravallischool.edu.in", "TCH-001", "M.Sc. Mathematics, B.Ed."},
		{"rajesh.nair@aravallischool.edu.in", "TCH-002", "M.Sc. Physics, B.Ed."},
		{"sunita.verma@aravallischool.edu.in", "TCH-003", "M.A. English, B.Ed."},
		{"vikram.kulkarni@aravallischool.edu.in", "TCH-004", "M.Tech Computer Science"},
		{"ananya.iyer@aravallischool.edu.in", "TCH-005", "M.Sc. Chemistry, B.Ed."},
		{"deepa.joshi@aravallischool.edu.in", "TCH-006", "M.A. Hindi, B.Ed."},
	}
	for _, ts := range teacherSpecs {
		uid := s.usersByEmail[ts.email]
		if uid == 0 {
			continue
		}
		var tid int64
		err := s.pool.QueryRow(ctx, `SELECT id FROM school_academics.teachers WHERE code = $1`, ts.code).Scan(&tid)
		if errors.Is(err, pgx.ErrNoRows) {
			if err := s.pool.QueryRow(ctx, `
				INSERT INTO school_academics.teachers (created_at, updated_at, user_id, code, qualifications)
				VALUES ($1, $1, $2, $3, $4) RETURNING id`,
				s.now, uid, ts.code, ts.qual).Scan(&tid); err != nil {
				return err
			}
			s.stats.Teachers++
		} else if err != nil {
			return err
		}
		s.teachersByEmail[ts.email] = tid
	}

	// Courses
	courses := []struct {
		code, name, level, subject, dept string
		elective                         bool
	}{
		{"ENG", "English Core", "All", "English", "Languages", false},
		{"HIN", "Hindi Course A", "Primary/Middle", "Hindi", "Languages", false},
		{"MATH", "Mathematics", "All", "Mathematics", "Mathematics", false},
		{"SCI", "Science", "Primary/Secondary", "Science", "Sciences", false},
		{"SST", "Social Science", "Middle/Secondary", "Social Science", "Humanities", false},
		{"CS", "Computer Science", "Secondary/Senior", "Computer Science", "Technology", true},
		{"PHY", "Physics", "Senior", "Physics", "Sciences", false},
		{"CHEM", "Chemistry", "Senior", "Chemistry", "Sciences", false},
		{"BIO", "Biology", "Senior", "Biology", "Sciences", true},
	}
	for _, c := range courses {
		var id int64
		err := s.pool.QueryRow(ctx, `SELECT id FROM school_academics.courses WHERE lower(code) = lower($1) AND deleted_at IS NULL LIMIT 1`, c.code).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			if err := s.pool.QueryRow(ctx, `
				INSERT INTO school_academics.courses (created_at, updated_at, name, code, level, subject, is_active, description, department, is_elective, max_marks)
				VALUES ($1, $1, $2, $3, $4, $5, true, '', $6, $7, 100) RETURNING id`,
				s.now, c.name, c.code, c.level, c.subject, c.dept, c.elective).Scan(&id); err != nil {
				return err
			}
			s.stats.Courses++
		} else if err != nil {
			return err
		}
		s.coursesByCode[c.code] = id
	}

	// Batches
	batches := []struct {
		key, code, name, level, programCode, room, teacherEmail string
		grade                                                   int
	}{
		{"1A", "1A-2026", "Class I - A", "Class I", "PRI", "G-101", "sunita.verma@aravallischool.edu.in", 1},
		{"5A", "5A-2026", "Class V - A", "Class V", "PRI", "F-201", "deepa.joshi@aravallischool.edu.in", 5},
		{"8A", "8A-2026", "Class VIII - A", "Class VIII", "MID", "F-208", "ananya.iyer@aravallischool.edu.in", 8},
		{"10A", "10A-2026", "Class X - A", "Class X", "SEC", "S-301", "meera.sharma@aravallischool.edu.in", 10},
		{"10B", "10B-2026", "Class X - B", "Class X", "SEC", "S-302", "vikram.kulkarni@aravallischool.edu.in", 10},
		{"12S", "12S-2026", "Class XII - Science", "Class XII", "SRSEC", "S-401", "rajesh.nair@aravallischool.edu.in", 12},
	}
	for _, b := range batches {
		var id int64
		err := s.pool.QueryRow(ctx, `SELECT id FROM school_academics.batches WHERE code = $1`, b.code).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			tid := s.teachersByEmail[b.teacherEmail]
			pid := s.programsByCode[b.programCode]
			if err := s.pool.QueryRow(ctx, `
				INSERT INTO school_academics.batches (created_at, updated_at, semester_id, program_id, name, code, level, is_active, description, grade_level, room_number, capacity, periods_per_day, class_teacher_id)
				VALUES ($1, $1, $2, $3, $4, $5, $6, true, '', $7, $8, 40, 5, $9) RETURNING id`,
				s.now, s.semesterID, pid, b.name, b.code, b.level, b.grade, b.room, tid).Scan(&id); err != nil {
				return err
			}
			s.stats.Batches++
		} else if err != nil {
			return err
		}
		if tid := s.teachersByEmail[b.teacherEmail]; tid > 0 {
			_, _ = s.pool.Exec(ctx, `INSERT INTO school_academics.batch_teachers (batch_id, teacher_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, id, tid)
		}
		s.batchesByCode[b.key] = id
	}

	// Assign courses & teachers to batches
	assigns := map[string][]struct{ course, teacher string }{
		"1A":  {{"ENG", "sunita.verma@aravallischool.edu.in"}, {"HIN", "deepa.joshi@aravallischool.edu.in"}, {"MATH", "meera.sharma@aravallischool.edu.in"}},
		"5A":  {{"ENG", "sunita.verma@aravallischool.edu.in"}, {"HIN", "deepa.joshi@aravallischool.edu.in"}, {"MATH", "meera.sharma@aravallischool.edu.in"}, {"SCI", "ananya.iyer@aravallischool.edu.in"}},
		"8A":  {{"ENG", "sunita.verma@aravallischool.edu.in"}, {"HIN", "deepa.joshi@aravallischool.edu.in"}, {"MATH", "meera.sharma@aravallischool.edu.in"}, {"SCI", "ananya.iyer@aravallischool.edu.in"}, {"SST", "sunita.verma@aravallischool.edu.in"}},
		"10A": {{"ENG", "sunita.verma@aravallischool.edu.in"}, {"MATH", "meera.sharma@aravallischool.edu.in"}, {"SCI", "rajesh.nair@aravallischool.edu.in"}, {"SST", "deepa.joshi@aravallischool.edu.in"}, {"CS", "vikram.kulkarni@aravallischool.edu.in"}},
		"10B": {{"ENG", "sunita.verma@aravallischool.edu.in"}, {"MATH", "meera.sharma@aravallischool.edu.in"}, {"SCI", "ananya.iyer@aravallischool.edu.in"}, {"SST", "deepa.joshi@aravallischool.edu.in"}, {"CS", "vikram.kulkarni@aravallischool.edu.in"}},
		"12S": {{"ENG", "sunita.verma@aravallischool.edu.in"}, {"PHY", "rajesh.nair@aravallischool.edu.in"}, {"CHEM", "ananya.iyer@aravallischool.edu.in"}, {"MATH", "meera.sharma@aravallischool.edu.in"}, {"CS", "vikram.kulkarni@aravallischool.edu.in"}},
	}
	for bKey, list := range assigns {
		batchID := s.batchesByCode[bKey]
		for _, a := range list {
			cid := s.coursesByCode[a.course]
			tid := s.teachersByEmail[a.teacher]
			if _, err := s.pool.Exec(ctx, `
				INSERT INTO school_academics.batch_courses (created_at, batch_id, course_id, teacher_id, periods_per_week)
				VALUES ($1, $2, $3, $4, 5)
				ON CONFLICT (batch_id, course_id) DO NOTHING`,
				s.now, batchID, cid, tid); err != nil {
				return err
			}
			if tid > 0 {
				_, _ = s.pool.Exec(ctx, `INSERT INTO school_academics.batch_teachers (batch_id, teacher_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, batchID, tid)
				_, _ = s.pool.Exec(ctx, `INSERT INTO school_academics.course_teachers (course_id, teacher_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, cid, tid)
			}
		}
	}

	// Timetable for all 6 batches (Mon–Sat, 5 periods)
	periodTimes := [][2]string{{"08:00", "08:45"}, {"08:45", "09:30"}, {"09:45", "10:30"}, {"10:30", "11:15"}, {"11:15", "12:00"}}
	rooms := map[string]string{"1A": "G-101", "5A": "F-201", "8A": "F-208", "10A": "S-301", "10B": "S-302", "12S": "S-401"}
	for _, bKey := range []string{"1A", "5A", "8A", "10A", "10B", "12S"} {
		batchID := s.batchesByCode[bKey]
		list := assigns[bKey]
		for day := 1; day <= 6; day++ {
			for p := 0; p < len(periodTimes); p++ {
				item := list[(day+p)%len(list)]
				tag, err := s.pool.Exec(ctx, `
					INSERT INTO school_academics.timetable_slots (created_at, updated_at, batch_id, course_id, teacher_id, day_of_week, period_no, start_time, end_time, room_number)
					VALUES ($1, $1, $2, $3, $4, $5, $6, $7::time, $8::time, $9)
					ON CONFLICT (batch_id, day_of_week, period_no) DO NOTHING`,
					s.now, batchID, s.coursesByCode[item.course], s.teachersByEmail[item.teacher], day, p+1, periodTimes[p][0], periodTimes[p][1], rooms[bKey])
				if err != nil {
					return err
				}
				if tag.RowsAffected() > 0 {
					s.stats.Timetable++
				}
			}
		}
	}
	return nil
}
