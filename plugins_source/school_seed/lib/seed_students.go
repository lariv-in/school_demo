package lib

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func (s *seedState) ensureGuardianParty(ctx context.Context, name, email, phone string) (int64, error) {
	if id, ok := s.partyByEmail[email]; ok {
		return id, nil
	}
	var contactID int64
	err := s.pool.QueryRow(ctx, `SELECT id FROM contacts.contacts WHERE email = $1 LIMIT 1`, email).Scan(&contactID)
	if errors.Is(err, pgx.ErrNoRows) {
		if err := s.pool.QueryRow(ctx, `
			INSERT INTO contacts.contacts (created_at, updated_at, name, email, phone, is_primary)
			VALUES ($1, $1, $2, $3, $4, false) RETURNING id`,
			s.now, name, email, phone).Scan(&contactID); err != nil {
			return 0, err
		}
	} else if err != nil {
		return 0, err
	}
	var partyID int64
	err = s.pool.QueryRow(ctx, `SELECT id FROM transacting_party.transacting_parties WHERE is_individual = true AND individual_id = $1`, contactID).Scan(&partyID)
	if errors.Is(err, pgx.ErrNoRows) {
		if err := s.pool.QueryRow(ctx, `
			INSERT INTO transacting_party.transacting_parties (created_at, updated_at, is_individual, individual_id)
			VALUES ($1, $1, true, $2) RETURNING id`, s.now, contactID).Scan(&partyID); err != nil {
			return 0, err
		}
	} else if err != nil {
		return 0, err
	}
	s.partyByEmail[email] = partyID
	return partyID, nil
}

func (s *seedState) seedStudents(ctx context.Context) error {
	type studSpec struct {
		batch, first, last, gender, blood, dob, guardian, gRel, gPhone, gEmail string
	}
	roster := []studSpec{
		// 10A (first student linked to demo student & parent accounts)
		{"10A", "Aarav", "Mehta", "Male", "B+", "2011-05-14", "Anil Mehta", "Father", "+919810300001", "anil.mehta@parent.aravallischool.edu.in"},
		{"10A", "Diya", "Kapoor", "Female", "O+", "2011-02-22", "Sanjay Kapoor", "Father", "+919810300002", "sanjay.kapoor@example.in"},
		{"10A", "Kabir", "Singh", "Male", "A+", "2011-08-09", "Harpreet Singh", "Father", "+919810300003", "harpreet.singh@example.in"},
		{"10A", "Anvi", "Deshmukh", "Female", "AB+", "2011-11-19", "Prakash Deshmukh", "Father", "+919810300004", "prakash.d@example.in"},
		{"10A", "Vivaan", "Reddy", "Male", "O-", "2011-03-30", "Srinivas Reddy", "Father", "+919810300005", "srinivas.r@example.in"},
		// 10B
		{"10B", "Ishaan", "Bhatia", "Male", "B+", "2011-07-11", "Rajiv Bhatia", "Father", "+919810300006", "rajiv.bhatia@example.in"},
		{"10B", "Saanvi", "Chatterjee", "Female", "A+", "2011-09-25", "Subhash Chatterjee", "Father", "+919810300007", "subhash.c@example.in"},
		{"10B", "Arjun", "Menon", "Male", "O+", "2011-01-17", "Arvind Menon", "Father", "+919810300008", "arvind.menon@example.in"},
		{"10B", "Myra", "Saxena", "Female", "B-", "2011-04-06", "Pankaj Saxena", "Father", "+919810300009", "pankaj.s@example.in"},
		{"10B", "Reyansh", "Gupta", "Male", "A+", "2011-12-03", "Manish Gupta", "Father", "+919810300010", "manish.gupta@example.in"},
		// 12S
		{"12S", "Riya", "Bansal", "Female", "O+", "2009-06-18", "Deepak Bansal", "Father", "+919810300011", "deepak.bansal@example.in"},
		{"12S", "Aditya", "Rao", "Male", "B+", "2009-03-12", "Mohan Rao", "Father", "+919810300012", "mohan.rao@example.in"},
		{"12S", "Tanvi", "Kulkarni", "Female", "AB+", "2009-10-08", "Girish Kulkarni", "Father", "+919810300013", "girish.k@example.in"},
		{"12S", "Siddharth", "Iyer", "Male", "A+", "2009-01-29", "Ramesh Iyer", "Father", "+919810300014", "ramesh.iyer@example.in"},
		{"12S", "Pooja", "Nair", "Female", "O+", "2009-08-21", "Kishore Nair", "Father", "+919810300015", "kishore.nair@example.in"},
		// 8A
		{"8A", "Ayaan", "Khan", "Male", "B+", "2013-05-05", "Farhan Khan", "Father", "+919810300016", "farhan.khan@example.in"},
		{"8A", "Megha", "Thakur", "Female", "O+", "2013-09-14", "Virender Thakur", "Father", "+919810300017", "virender.t@example.in"},
		{"8A", "Pranav", "Joshi", "Male", "A+", "2013-02-27", "Nitin Joshi", "Father", "+919810300018", "nitin.joshi@example.in"},
		{"8A", "Kavya", "Pillai", "Female", "AB-", "2013-11-02", "Sujith Pillai", "Father", "+919810300019", "sujith.p@example.in"},
		{"8A", "Dev", "Tiwari", "Male", "O+", "2013-07-23", "Alok Tiwari", "Father", "+919810300020", "alok.tiwari@example.in"},
		// 5A
		{"5A", "Advait", "Mishra", "Male", "A+", "2016-04-19", "Rakesh Mishra", "Father", "+919810300021", "rakesh.m@example.in"},
		{"5A", "Nisha", "Saini", "Female", "B+", "2016-06-30", "Vinod Saini", "Father", "+919810300022", "vinod.saini@example.in"},
		{"5A", "Kunal", "Arora", "Male", "O+", "2016-12-12", "Tarun Arora", "Father", "+919810300023", "tarun.arora@example.in"},
		{"5A", "Shreya", "Das", "Female", "A-", "2016-03-08", "Partha Das", "Father", "+919810300024", "partha.das@example.in"},
		{"5A", "Rohan", "Patel", "Male", "B+", "2016-10-24", "Kiran Patel", "Father", "+919810300025", "kiran.patel@example.in"},
		// 1A
		{"1A", "Siya", "Verma", "Female", "O+", "2020-02-15", "Amit Verma", "Father", "+919810300026", "amit.verma@example.in"},
		{"1A", "Vihaan", "Bose", "Male", "A+", "2020-05-28", "Anirban Bose", "Father", "+919810300027", "anirban.b@example.in"},
		{"1A", "Tara", "Malik", "Female", "B+", "2020-08-19", "Gaurav Malik", "Father", "+919810300028", "gaurav.m@example.in"},
		{"1A", "Yash", "Yadav", "Male", "O+", "2020-11-11", "Sandeep Yadav", "Father", "+919810300029", "sandeep.y@example.in"},
		{"1A", "Kiara", "Seth", "Female", "AB+", "2020-01-04", "Nikhil Seth", "Father", "+919810300030", "nikhil.seth@example.in"},
	}

	rollCounter := map[string]int{}
	for idx, st := range roster {
		studentNo := fmt.Sprintf("APS-2026-%03d", idx+1)
		rollCounter[st.batch]++
		rollNo := fmt.Sprintf("%02d", rollCounter[st.batch])
		partyID, err := s.ensureGuardianParty(ctx, st.guardian, st.gEmail, st.gPhone)
		if err != nil {
			return err
		}
		var userID, parentID *int64
		if idx == 0 {
			if uid := s.usersByEmail["aarav.mehta@student.aravallischool.edu.in"]; uid > 0 {
				userID = &uid
			}
			if uid := s.usersByEmail["anil.mehta@parent.aravallischool.edu.in"]; uid > 0 {
				parentID = &uid
			}
		} else if idx == 20 {
			if uid := s.usersByEmail["anil.mehta@parent.aravallischool.edu.in"]; uid > 0 {
				parentID = &uid
			}
		}
		var id int64
		err = s.pool.QueryRow(ctx, `SELECT id FROM school_students.students WHERE student_no = $1`, studentNo).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			if err := s.pool.QueryRow(ctx, `
				INSERT INTO school_students.students (
					created_at, updated_at, created_by_id, user_id, student_no, dob, roll_no, first_name, last_name, full_name,
					gender, blood_group, status, admission_date,
					guardian_name, guardian_relation, guardian_phone, guardian_email,
					address, city, state, pin_code, parent_user_id, transacting_party_id
				) VALUES (
					$1, $1, $2, $3, $4, $5::date, $6, $7, $8, $9,
					$10, $11, 'active', '2026-04-01'::date,
					$12, $13, $14, $15,
					'Pocket 4, Sector 14, Dwarka', 'New Delhi', 'Delhi', '110078', $16, $17
				) RETURNING id`,
				s.now, s.adminUserID, userID, studentNo, st.dob, rollNo, st.first, st.last, st.first+" "+st.last,
				st.gender, st.blood,
				st.guardian, st.gRel, st.gPhone, st.gEmail,
				parentID, partyID,
			).Scan(&id); err != nil {
				return err
			}
			s.stats.Students++
		} else if err != nil {
			return err
		}
		if parentID != nil {
			_, _ = s.pool.Exec(ctx, `UPDATE school_students.students SET parent_user_id = $1 WHERE id = $2 AND parent_user_id IS NULL`, *parentID, id)
		}
		s.studentsByNo[studentNo] = id
		batchID := s.batchesByCode[st.batch]
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO school_students.academic_records (created_at, updated_at, student_id, semester_id, batch_id, roll_no, enrolled_on, status)
			VALUES ($1, $1, $2, $3, $4, $5, '2026-04-01'::date, 'active')
			ON CONFLICT (student_id, semester_id) DO NOTHING`,
			s.now, id, s.semesterID, batchID, rollNo); err != nil {
			return err
		}
		_, _ = s.pool.Exec(ctx, `INSERT INTO school_students.batch_students (batch_id, student_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, batchID, id)
		_, _ = s.pool.Exec(ctx, `
			INSERT INTO school_students.course_students (course_id, student_id)
			SELECT bc.course_id, $2 FROM school_academics.batch_courses bc WHERE bc.batch_id = $1
			ON CONFLICT DO NOTHING`, batchID, id)
	}
	return nil
}
