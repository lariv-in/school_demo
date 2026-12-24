package lib

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lariv-in/lariv/core"
	common "github.com/lariv-in/lariv/plugins/school_common/lib"
	usersLib "github.com/lariv-in/lariv/plugins/users/lib"
)

type Stats struct {
	Users              int
	Employees          int
	Programs           int
	Teachers           int
	Batches            int
	Courses            int
	Timetable          int
	Students           int
	AttendanceSessions int
	Exams              int
	Marks              int
	Accounts           int
	Products           int
	Invoices           int
	Leads              int
	Stocks             int
	Tasks              int
}

type seedState struct {
	pool        *pgxpool.Pool
	setPassword usersLib.SetPasswordFunc
	password    string
	now         time.Time
	stats       Stats

	adminUserID     int64
	usersByEmail    map[string]int64
	teachersByEmail map[string]int64
	programsByCode  map[string]int64
	semesterID      int64
	batchesByCode   map[string]int64
	coursesByCode   map[string]int64
	studentsByNo    map[string]int64
	partyByEmail    map[string]int64
}

func SeedAll(ctx context.Context, app *core.App, password string) (Stats, error) {
	pool, ok := app.GetItem[*pgxpool.Pool]("db", "pg")
	if !ok || pool == nil {
		return Stats{}, errors.New("database pool not found on app bus")
	}
	setPwd, ok := app.GetItem[usersLib.SetPasswordFunc]("users", "services", "set_password")
	if !ok || setPwd == nil {
		return Stats{}, errors.New("users.services.set_password not found on app bus")
	}
	if password == "" {
		password = "SchoolDemo@2026"
	}
	s := &seedState{
		pool:            pool,
		setPassword:     setPwd,
		password:        password,
		now:             time.Now().UTC(),
		usersByEmail:    map[string]int64{},
		teachersByEmail: map[string]int64{},
		programsByCode:  map[string]int64{},
		batchesByCode:   map[string]int64{},
		coursesByCode:   map[string]int64{},
		studentsByNo:    map[string]int64{},
		partyByEmail:    map[string]int64{},
	}
	if err := s.seedUsersAndStaff(ctx); err != nil {
		return s.stats, fmt.Errorf("seed users/staff: %w", err)
	}
	if err := s.seedAcademics(ctx); err != nil {
		return s.stats, fmt.Errorf("seed academics: %w", err)
	}
	if err := s.seedStudents(ctx); err != nil {
		return s.stats, fmt.Errorf("seed students: %w", err)
	}
	if err := s.seedAttendanceAndExams(ctx); err != nil {
		return s.stats, fmt.Errorf("seed attendance/exams: %w", err)
	}
	if err := s.seedERP(ctx); err != nil {
		return s.stats, fmt.Errorf("seed erp: %w", err)
	}
	return s.stats, nil
}

func (s *seedState) ensureUser(ctx context.Context, name, email, phone, role string) (int64, bool, error) {
	if id, ok := s.usersByEmail[email]; ok {
		return id, false, nil
	}
	var id int64
	err := s.pool.QueryRow(ctx, `SELECT id FROM users.users WHERE email = $1`, email).Scan(&id)
	if err == nil {
		s.usersByEmail[email] = id
		return id, false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, false, err
	}
	err = s.pool.QueryRow(ctx, `
		INSERT INTO users.users (created_at, updated_at, name, email, phone, role, timezone)
		VALUES ($1, $1, $2, $3, $4, $5, 'Asia/Kolkata')
		RETURNING id`, s.now, name, email, phone, role).Scan(&id)
	if err != nil {
		return 0, false, err
	}
	if _, err := s.setPassword(ctx, id, s.password); err != nil {
		return 0, false, err
	}
	s.usersByEmail[email] = id
	s.stats.Users++
	return id, true, nil
}

func (s *seedState) ensureEmployee(ctx context.Context, userID int64, code, qual string, salary float64, joining string) error {
	var id int64
	err := s.pool.QueryRow(ctx, `SELECT id FROM hr.hr_employees WHERE employee_code = $1`, code).Scan(&id)
	if err == nil {
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO hr.hr_employees (created_at, updated_at, user_id, employee_code, verified, nationality, qualifications, date_of_joining, base_salary)
		VALUES ($1, $1, $2, $3, true, 'Indian', $4, $5::date, $6)`,
		s.now, userID, code, qual, joining, salary)
	if err == nil {
		s.stats.Employees++
	}
	return err
}

func (s *seedState) seedUsersAndStaff(ctx context.Context) error {
	type staffSpec struct {
		name, email, phone, role, code, qual, joining string
		salary                                        float64
	}
	staff := []staffSpec{
		{"Dr. Kavita Rao", "principal@aravallischool.edu.in", "+919810100001", common.RolePrincipal, "APS-ADM-001", "Ph.D. Education, M.Ed.", "2018-04-01", 145000},
		{"Rohan Malhotra", "admin@aravallischool.edu.in", "+919810100002", common.RoleSchoolAdmin, "APS-ADM-002", "MBA Education Management", "2020-06-15", 85000},
		{"Neha Agarwal", "accounts@aravallischool.edu.in", "+919810100003", common.RoleAccountant, "APS-FIN-001", "M.Com, CA Inter", "2021-04-01", 68000},
		{"Priya Kapoor", "admissions@aravallischool.edu.in", "+919810100004", common.RoleAdmissions, "APS-ADM-003", "M.A. Psychology", "2022-01-10", 56000},
		{"Suresh Menon", "library@aravallischool.edu.in", "+919810100005", common.RoleLibrarian, "APS-LIB-001", "M.Lib.Sc.", "2019-07-01", 48000},
		{"Meera Sharma", "meera.sharma@aravallischool.edu.in", "+919810100011", common.RoleTeacher, "APS-TCH-001", "M.Sc. Mathematics, B.Ed.", "2019-04-01", 64000},
		{"Rajesh Nair", "rajesh.nair@aravallischool.edu.in", "+919810100012", common.RoleTeacher, "APS-TCH-002", "M.Sc. Physics, B.Ed.", "2020-04-01", 66000},
		{"Sunita Verma", "sunita.verma@aravallischool.edu.in", "+919810100013", common.RoleTeacher, "APS-TCH-003", "M.A. English, B.Ed.", "2018-07-01", 62000},
		{"Vikram Kulkarni", "vikram.kulkarni@aravallischool.edu.in", "+919810100014", common.RoleTeacher, "APS-TCH-004", "M.Tech Computer Science", "2021-07-15", 70000},
		{"Ananya Iyer", "ananya.iyer@aravallischool.edu.in", "+919810100015", common.RoleTeacher, "APS-TCH-005", "M.Sc. Chemistry, B.Ed.", "2022-04-01", 60000},
		{"Deepa Joshi", "deepa.joshi@aravallischool.edu.in", "+919810100016", common.RoleTeacher, "APS-TCH-006", "M.A. Hindi, B.Ed.", "2019-08-01", 58000},
	}
	for _, st := range staff {
		uid, _, err := s.ensureUser(ctx, st.name, st.email, st.phone, st.role)
		if err != nil {
			return err
		}
		if st.role == common.RolePrincipal {
			s.adminUserID = uid
		}
		if err := s.ensureEmployee(ctx, uid, st.code, st.qual, st.salary, st.joining); err != nil {
			return err
		}
	}
	if _, _, err := s.ensureUser(ctx, "Aarav Mehta", "aarav.mehta@student.aravallischool.edu.in", "+919810200001", common.RoleStudent); err != nil {
		return err
	}
	if _, _, err := s.ensureUser(ctx, "Anil Mehta", "anil.mehta@parent.aravallischool.edu.in", "+919810300001", common.RoleParent); err != nil {
		return err
	}
	return nil
}
