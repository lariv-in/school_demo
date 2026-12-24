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
	usersLib "github.com/lariv-in/lariv/plugins/users/lib"
)

type BatchStrength struct {
	BatchID   int64
	BatchName string
	Count     int
	Capacity  int
}

type StudentKPIs struct {
	TotalVisible int
	ActiveCount  int
	NewThisMonth int
	UserLinked   int
	ParentLinked int
	BatchCount   int
}

type FeeInvoiceSummary struct {
	ID      int64
	Number  string
	Date    string
	Amount  float64
	Status  string
	Remarks string
}

type PickerOption struct {
	ID    int64
	Label string
}

type ListParams struct {
	Query    string
	BatchID  int64
	Status   string
	Gender   string
	Sort     string
	Page     int
	PageSize int
}

type ListResult struct {
	Rows  []Student
	Total int
	Page  int
	Pages int
}

func scopeWhere(actor usersLib.Actor, addArg func(any) string) string {
	if common.IsAdmin(actor.Role, actor.Superuser) ||
		actor.Role == common.RoleAccountant ||
		actor.Role == common.RoleAdmissions ||
		actor.Role == common.RoleLibrarian {
		return ""
	}
	ph := addArg(actor.UserID)
	switch actor.Role {
	case common.RoleStudent:
		return "s.user_id = " + ph
	case common.RoleParent:
		return "s.parent_user_id = " + ph
	case common.RoleTeacher:
		return `EXISTS (
			SELECT 1 FROM school_students.academic_records ar
			JOIN school_academics.batches b ON b.id = ar.batch_id
			JOIN school_academics.teachers t ON t.user_id = ` + ph + ` AND t.deleted_at IS NULL
			WHERE ar.student_id = s.id AND (
				b.class_teacher_id = t.id
				OR EXISTS (SELECT 1 FROM school_academics.batch_courses bc WHERE bc.batch_id = b.id AND bc.teacher_id = t.id)
				OR EXISTS (SELECT 1 FROM school_academics.batch_teachers bt WHERE bt.batch_id = b.id AND bt.teacher_id = t.id)
			)
		)`
	default:
		return "1 = 0"
	}
}

func studentSortSQL(sortSpec string) string {
	col, dir := common.ParseSortSpec(sortSpec)
	orderDir := "ASC"
	if dir == "desc" {
		orderDir = "DESC"
	}
	switch strings.ToLower(col) {
	case "student_no":
		return "s.student_no " + orderDir + ", s.id ASC"
	case "roll_no":
		return "NULLIF(s.roll_no, '') " + orderDir + " NULLS LAST, s.full_name ASC"
	case "batch":
		return "COALESCE(cur.batch_name, '') " + orderDir + ", s.full_name ASC"
	case "status":
		return "s.status " + orderDir + ", s.full_name ASC"
	case "admission_date":
		return "s.admission_date " + orderDir + " NULLS LAST, s.id DESC"
	default:
		return "s.full_name " + orderDir + ", s.id ASC"
	}
}

func listStudents(ctx context.Context, pool *pgxpool.Pool, actor usersLib.Actor, p ListParams) (ListResult, error) {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = 20
	}
	conds := []string{"s.deleted_at IS NULL"}
	args := []any{}
	addArg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	if sc := scopeWhere(actor, addArg); sc != "" {
		conds = append(conds, sc)
	}
	if p.Status != "" {
		conds = append(conds, "s.status = "+addArg(p.Status))
	}
	if p.Gender != "" {
		conds = append(conds, "lower(s.gender) = lower("+addArg(p.Gender)+")")
	}
	if p.BatchID > 0 {
		conds = append(conds, "EXISTS (SELECT 1 FROM school_students.academic_records ar2 WHERE ar2.student_id = s.id AND ar2.batch_id = "+addArg(p.BatchID)+" AND ar2.status = 'active')")
	}
	if q := strings.TrimSpace(p.Query); q != "" {
		ph := addArg("%" + strings.ToLower(q) + "%")
		conds = append(conds, "(lower(s.full_name) LIKE "+ph+" OR lower(s.student_no) LIKE "+ph+" OR lower(s.guardian_name) LIKE "+ph+" OR lower(s.guardian_phone) LIKE "+ph+")")
	}
	where := strings.Join(conds, " AND ")
	var total int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM school_students.students s WHERE `+where, args...).Scan(&total); err != nil {
		return ListResult{}, err
	}
	pages := (total + p.PageSize - 1) / p.PageSize
	if pages < 1 {
		pages = 1
	}
	if p.Page > pages {
		p.Page = pages
	}
	offset := (p.Page - 1) * p.PageSize
	limPh := addArg(p.PageSize)
	offPh := addArg(offset)
	rows, err := pool.Query(ctx, `
		SELECT s.id, s.student_no, s.roll_no, s.first_name, s.last_name, s.full_name,
		       s.dob, s.gender, s.blood_group, s.status, s.admission_date,
		       s.guardian_name, s.guardian_relation, s.guardian_phone, s.guardian_email,
		       s.address, s.city, s.state, s.pin_code,
		       COALESCE(s.user_id, 0), COALESCE(s.parent_user_id, 0), COALESCE(s.transacting_party_id, 0),
		       s.remarks,
		       COALESCE(cur.batch_id, 0), COALESCE(cur.batch_name, ''), COALESCE(cur.sem_name, '')
		FROM school_students.students s
		LEFT JOIN LATERAL (
			SELECT ar.batch_id, (b.name || ' (' || b.code || ')') AS batch_name, sem.name AS sem_name
			FROM school_students.academic_records ar
			JOIN school_academics.semesters sem ON sem.id = ar.semester_id
			LEFT JOIN school_academics.batches b ON b.id = ar.batch_id
			WHERE ar.student_id = s.id AND ar.status = 'active'
			ORDER BY sem.is_current DESC, sem.start_at DESC
			LIMIT 1
		) cur ON true
		WHERE `+where+`
		ORDER BY `+studentSortSQL(p.Sort)+`
		LIMIT `+limPh+` OFFSET `+offPh, args...)
	if err != nil {
		return ListResult{}, err
	}
	defer rows.Close()
	var items []Student
	for rows.Next() {
		var st Student
		if err := rows.Scan(
			&st.ID, &st.StudentNo, &st.RollNo, &st.FirstName, &st.LastName, &st.FullName,
			&st.DOB, &st.Gender, &st.BloodGroup, &st.Status, &st.AdmissionDate,
			&st.GuardianName, &st.GuardianRelation, &st.GuardianPhone, &st.GuardianEmail,
			&st.Address, &st.City, &st.State, &st.PinCode,
			&st.UserID, &st.ParentUserID, &st.TransactingPartyID,
			&st.Remarks,
			&st.CurrentBatchID, &st.CurrentBatchName, &st.CurrentSemesterName,
		); err != nil {
			return ListResult{}, err
		}
		items = append(items, st)
	}
	return ListResult{Rows: items, Total: total, Page: p.Page, Pages: pages}, rows.Err()
}

func getStudentKPIs(ctx context.Context, pool *pgxpool.Pool, actor usersLib.Actor) StudentKPIs {
	args := []any{}
	addArg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	where := "s.deleted_at IS NULL"
	if sc := scopeWhere(actor, addArg); sc != "" {
		where += " AND " + sc
	}
	var k StudentKPIs
	_ = pool.QueryRow(ctx, `
		SELECT count(*)::int,
		       count(*) FILTER (WHERE s.status = 'active')::int,
		       count(*) FILTER (WHERE s.admission_date >= date_trunc('month', current_date))::int,
		       count(*) FILTER (WHERE s.user_id IS NOT NULL)::int,
		       count(*) FILTER (WHERE s.parent_user_id IS NOT NULL)::int
		FROM school_students.students s
		WHERE `+where, args...).Scan(&k.TotalVisible, &k.ActiveCount, &k.NewThisMonth, &k.UserLinked, &k.ParentLinked)
	_ = pool.QueryRow(ctx, `SELECT count(*)::int FROM school_academics.batches WHERE deleted_at IS NULL`).Scan(&k.BatchCount)
	return k
}

func getStudentScoped(ctx context.Context, pool *pgxpool.Pool, id int64, actor usersLib.Actor) (Student, error) {
	args := []any{id}
	addArg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	where := "s.id = $1 AND s.deleted_at IS NULL"
	if sc := scopeWhere(actor, addArg); sc != "" {
		where += " AND " + sc
	}
	var st Student
	err := pool.QueryRow(ctx, `
		SELECT s.id, s.student_no, s.roll_no, s.first_name, s.last_name, s.full_name,
		       s.dob, s.gender, s.blood_group, s.status, s.admission_date,
		       s.guardian_name, s.guardian_relation, s.guardian_phone, s.guardian_email,
		       s.address, s.city, s.state, s.pin_code,
		       COALESCE(s.user_id, 0), COALESCE(s.parent_user_id, 0), COALESCE(s.transacting_party_id, 0),
		       s.remarks,
		       COALESCE(cur.batch_id, 0), COALESCE(cur.batch_name, ''), COALESCE(cur.sem_name, '')
		FROM school_students.students s
		LEFT JOIN LATERAL (
			SELECT ar.batch_id, (b.name || ' (' || b.code || ')') AS batch_name, sem.name AS sem_name
			FROM school_students.academic_records ar
			JOIN school_academics.semesters sem ON sem.id = ar.semester_id
			LEFT JOIN school_academics.batches b ON b.id = ar.batch_id
			WHERE ar.student_id = s.id AND ar.status = 'active'
			ORDER BY sem.is_current DESC, sem.start_at DESC
			LIMIT 1
		) cur ON true
		WHERE `+where, args...,
	).Scan(
		&st.ID, &st.StudentNo, &st.RollNo, &st.FirstName, &st.LastName, &st.FullName,
		&st.DOB, &st.Gender, &st.BloodGroup, &st.Status, &st.AdmissionDate,
		&st.GuardianName, &st.GuardianRelation, &st.GuardianPhone, &st.GuardianEmail,
		&st.Address, &st.City, &st.State, &st.PinCode,
		&st.UserID, &st.ParentUserID, &st.TransactingPartyID,
		&st.Remarks,
		&st.CurrentBatchID, &st.CurrentBatchName, &st.CurrentSemesterName,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Student{}, common.NotFoundError{Message: "student not found"}
	}
	return st, err
}

func saveStudent(ctx context.Context, pool *pgxpool.Pool, id int64, actor usersLib.Actor, w StudentWrite) (Student, error) {
	first := strings.TrimSpace(w.FirstName)
	last := strings.TrimSpace(w.LastName)
	studentNo := strings.TrimSpace(w.StudentNo)
	if first == "" || studentNo == "" {
		return Student{}, common.ValidationError{Message: "Student number and first name are required."}
	}
	fullName := strings.TrimSpace(first + " " + last)
	dob, err := common.OptionalDate(w.DOB)
	if err != nil {
		return Student{}, err
	}
	admDate, err := common.OptionalDate(w.AdmissionDate)
	if err != nil {
		return Student{}, err
	}
	status := ParseStatus(strings.TrimSpace(w.Status))
	now := time.Now().UTC()
	tx, err := pool.Begin(ctx)
	if err != nil {
		return Student{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if id == 0 {
		err = tx.QueryRow(ctx, `
			INSERT INTO school_students.students (
				created_at, updated_at, created_by_id, user_id, student_no, dob, roll_no, first_name, last_name, full_name,
				gender, blood_group, status, admission_date,
				guardian_name, guardian_relation, guardian_phone, guardian_email,
				address, city, state, pin_code, parent_user_id, transacting_party_id, remarks
			) VALUES (
				$1, $1, $2, $3, $4, $5, $6, $7, $8, $9,
				$10, $11, $12, $13,
				$14, $15, $16, $17,
				$18, $19, $20, $21, $22, $23, $24
			) RETURNING id`,
			now, actor.UserID, w.UserID, studentNo, dob, strings.TrimSpace(w.RollNo), first, last, fullName,
			strings.TrimSpace(w.Gender), strings.TrimSpace(w.BloodGroup), status, admDate,
			strings.TrimSpace(w.GuardianName), strings.TrimSpace(w.GuardianRelation), strings.TrimSpace(w.GuardianPhone), strings.TrimSpace(w.GuardianEmail),
			strings.TrimSpace(w.Address), strings.TrimSpace(w.City), strings.TrimSpace(w.State), strings.TrimSpace(w.PinCode),
			w.ParentUserID, w.TransactingPartyID, strings.TrimSpace(w.Remarks),
		).Scan(&id)
		if err != nil {
			return Student{}, err
		}
	} else {
		_, err = tx.Exec(ctx, `
			UPDATE school_students.students SET
				updated_at = $1, user_id = $2, student_no = $3, dob = $4, roll_no = $5, first_name = $6, last_name = $7, full_name = $8,
				gender = $9, blood_group = $10, status = $11, admission_date = $12,
				guardian_name = $13, guardian_relation = $14, guardian_phone = $15, guardian_email = $16,
				address = $17, city = $18, state = $19, pin_code = $20,
				parent_user_id = $21, transacting_party_id = $22, remarks = $23
			WHERE id = $24 AND deleted_at IS NULL`,
			now, w.UserID, studentNo, dob, strings.TrimSpace(w.RollNo), first, last, fullName,
			strings.TrimSpace(w.Gender), strings.TrimSpace(w.BloodGroup), status, admDate,
			strings.TrimSpace(w.GuardianName), strings.TrimSpace(w.GuardianRelation), strings.TrimSpace(w.GuardianPhone), strings.TrimSpace(w.GuardianEmail),
			strings.TrimSpace(w.Address), strings.TrimSpace(w.City), strings.TrimSpace(w.State), strings.TrimSpace(w.PinCode),
			w.ParentUserID, w.TransactingPartyID, strings.TrimSpace(w.Remarks),
			id,
		)
		if err != nil {
			return Student{}, err
		}
	}
	if w.BatchID > 0 {
		var semesterID int64
		if err := tx.QueryRow(ctx, `SELECT semester_id FROM school_academics.batches WHERE id = $1`, w.BatchID).Scan(&semesterID); err == nil {
			_, err = tx.Exec(ctx, `
				INSERT INTO school_students.academic_records (created_at, updated_at, student_id, semester_id, batch_id, roll_no, enrolled_on, status)
				VALUES ($1, $1, $2, $3, $4, $5, $6, 'active')
				ON CONFLICT (student_id, semester_id)
				DO UPDATE SET updated_at = EXCLUDED.updated_at, batch_id = EXCLUDED.batch_id, roll_no = EXCLUDED.roll_no, status = 'active'`,
				now, id, semesterID, w.BatchID, strings.TrimSpace(w.RollNo), now)
			if err != nil {
				return Student{}, err
			}
			_, err = tx.Exec(ctx, `INSERT INTO school_students.batch_students (batch_id, student_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, w.BatchID, id)
			if err != nil {
				return Student{}, err
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return Student{}, err
	}
	return getStudentScoped(ctx, pool, id, actor)
}

func softDeleteStudent(ctx context.Context, pool *pgxpool.Pool, id int64) error {
	_, err := pool.Exec(ctx, `UPDATE school_students.students SET deleted_at = $1, updated_at = $1 WHERE id = $2`, time.Now().UTC(), id)
	return err
}

func listAcademicRecords(ctx context.Context, pool *pgxpool.Pool, studentID int64) ([]AcademicRecord, error) {
	rows, err := pool.Query(ctx, `
		SELECT ar.id, ar.student_id, ar.semester_id, sem.name, COALESCE(ar.batch_id, 0),
		       COALESCE(b.name || ' (' || b.code || ')', ''), ar.roll_no, ar.enrolled_on, ar.status
		FROM school_students.academic_records ar
		JOIN school_academics.semesters sem ON sem.id = ar.semester_id
		LEFT JOIN school_academics.batches b ON b.id = ar.batch_id
		WHERE ar.student_id = $1
		ORDER BY sem.start_at DESC`, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AcademicRecord
	for rows.Next() {
		var r AcademicRecord
		if err := rows.Scan(&r.ID, &r.StudentID, &r.SemesterID, &r.SemesterName, &r.BatchID, &r.BatchName, &r.RollNo, &r.EnrolledOn, &r.Status); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func listFeeInvoicesForParty(ctx context.Context, pool *pgxpool.Pool, partyID int64) ([]FeeInvoiceSummary, error) {
	if partyID <= 0 {
		return nil, nil
	}
	rows, err := pool.Query(ctx, `
		SELECT pi.id, pi.number, to_char(pi.datetime, 'DD Mon YYYY'),
		       COALESCE(sum(pil.pre_tax_amount), 0)::float8, pi.status::text, COALESCE(pi.remarks, '')
		FROM finance_invoices.posted_invoices pi
		LEFT JOIN finance_invoices.posted_invoice_lines pil ON pil.posted_invoice_id = pi.id
		WHERE pi.transacting_party_id = $1
		GROUP BY pi.id, pi.number, pi.datetime, pi.status, pi.remarks
		ORDER BY pi.datetime DESC, pi.id DESC`, partyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []FeeInvoiceSummary
	for rows.Next() {
		var inv FeeInvoiceSummary
		if err := rows.Scan(&inv.ID, &inv.Number, &inv.Date, &inv.Amount, &inv.Status, &inv.Remarks); err != nil {
			return nil, err
		}
		out = append(out, inv)
	}
	return out, rows.Err()
}

func batchStrengths(ctx context.Context, pool *pgxpool.Pool) ([]BatchStrength, error) {
	rows, err := pool.Query(ctx, `
		SELECT b.id, (b.name || ' (' || b.code || ')'), count(st.id)::int, b.capacity
		FROM school_academics.batches b
		LEFT JOIN school_students.academic_records ar ON ar.batch_id = b.id AND ar.status = 'active'
		LEFT JOIN school_students.students st ON st.id = ar.student_id AND st.deleted_at IS NULL AND st.status = 'active'
		WHERE b.deleted_at IS NULL
		GROUP BY b.id, b.grade_level, b.name, b.code, b.capacity
		ORDER BY b.grade_level ASC, b.name ASC, b.code ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BatchStrength
	for rows.Next() {
		var ss BatchStrength
		if err := rows.Scan(&ss.BatchID, &ss.BatchName, &ss.Count, &ss.Capacity); err != nil {
			return nil, err
		}
		out = append(out, ss)
	}
	return out, rows.Err()
}

func listBatchOptions(ctx context.Context, pool *pgxpool.Pool) ([]PickerOption, error) {
	rows, err := pool.Query(ctx, `
		SELECT b.id, (b.name || ' (' || b.code || ' — ' || sem.name || ')')
		FROM school_academics.batches b
		JOIN school_academics.semesters sem ON sem.id = b.semester_id
		WHERE b.deleted_at IS NULL
		ORDER BY sem.is_current DESC, b.grade_level ASC, b.name ASC, b.code ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PickerOption
	for rows.Next() {
		var row PickerOption
		if err := rows.Scan(&row.ID, &row.Label); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func listUserOptionsByRole(ctx context.Context, pool *pgxpool.Pool, role string) []PickerOption {
	rows, err := pool.Query(ctx, `SELECT id, name || ' (' || COALESCE(email, '') || ')' FROM users.users WHERE role = $1 ORDER BY name ASC`, role)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []PickerOption
	for rows.Next() {
		var o PickerOption
		if err := rows.Scan(&o.ID, &o.Label); err == nil {
			out = append(out, o)
		}
	}
	return out
}

func listPartyOptions(ctx context.Context, pool *pgxpool.Pool) []PickerOption {
	rows, err := pool.Query(ctx, `
		SELECT tp.id, COALESCE(c.name, co.name, 'Party #' || tp.id::text)
		FROM transacting_party.transacting_parties tp
		LEFT JOIN contacts.contacts c ON c.id = tp.individual_id
		LEFT JOIN companies.companies co ON co.id = tp.company_id
		ORDER BY 2 ASC LIMIT 200`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []PickerOption
	for rows.Next() {
		var o PickerOption
		if err := rows.Scan(&o.ID, &o.Label); err == nil {
			out = append(out, o)
		}
	}
	return out
}

func getStudentService(app *core.App) GetStudentFunc {
	return func(ctx context.Context, id int64, actor usersLib.Actor) (StudentSummary, bool, error) {
		pool, err := common.PoolFromApp(app)
		if err != nil {
			return StudentSummary{}, false, err
		}
		st, err := getStudentScoped(ctx, pool, id, actor)
		if err != nil {
			var nf common.NotFoundError
			if errors.As(err, &nf) {
				return StudentSummary{}, false, nil
			}
			return StudentSummary{}, false, err
		}
		return StudentSummary{
			ID: st.ID, StudentNo: st.StudentNo, RollNo: st.RollNo,
			FullName: st.FullName, BatchID: st.CurrentBatchID, BatchName: st.CurrentBatchName, Status: st.Status,
		}, true, nil
	}
}

func listByBatchService(app *core.App) ListByBatchFunc {
	return func(ctx context.Context, batchID int64) ([]StudentSummary, error) {
		pool, err := common.PoolFromApp(app)
		if err != nil {
			return nil, err
		}
		rows, err := pool.Query(ctx, `
			SELECT s.id, s.student_no, COALESCE(NULLIF(ar.roll_no, ''), s.roll_no), s.full_name, ar.batch_id, (b.name || ' (' || b.code || ')'), s.status
			FROM school_students.academic_records ar
			JOIN school_students.students s ON s.id = ar.student_id
			JOIN school_academics.batches b ON b.id = ar.batch_id
			WHERE ar.batch_id = $1 AND ar.status = 'active' AND s.deleted_at IS NULL AND s.status = 'active'
			ORDER BY COALESCE(NULLIF(ar.roll_no, ''), s.roll_no, '9999'), s.full_name ASC`, batchID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var out []StudentSummary
		for rows.Next() {
			var s StudentSummary
			if err := rows.Scan(&s.ID, &s.StudentNo, &s.RollNo, &s.FullName, &s.BatchID, &s.BatchName, &s.Status); err != nil {
				return nil, err
			}
			out = append(out, s)
		}
		return out, rows.Err()
	}
}

func parseInt64(s string) int64 {
	n, _ := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	return n
}
