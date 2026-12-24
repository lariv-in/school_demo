package lib

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/lariv-in/lariv/core"
	common "github.com/lariv-in/lariv/plugins/school_common/lib"
	"github.com/lariv-in/lariv/plugins/school_students/lib/fragments"
	usersLib "github.com/lariv-in/lariv/plugins/users/lib"
	webcomponents "github.com/lariv-in/lariv/plugins/web_components/lib"
)

var studentColumns = []webcomponents.ColumnSpec{
	{Key: "student_no", Label: "Student No.", Default: true},
	{Key: "roll_no", Label: "Roll No.", Default: true},
	{Key: "name", Label: "Student", Default: true},
	{Key: "batch", Label: "Batch", Default: true},
	{Key: "guardian", Label: "Guardian", Default: true},
	{Key: "phone", Label: "Phone", Default: true},
	{Key: "status", Label: "Status", Default: true},
	{Key: "blood_group", Label: "Blood Group", Default: false},
}

func canManage(app *core.App, actor usersLib.Actor) bool {
	return actor.Superuser || usersLib.Allowed(app, AllowManage, actor.Role)
}

func canViewFinance(actor usersLib.Actor) bool {
	return common.IsAdmin(actor.Role, actor.Superuser) || actor.Role == common.RoleAccountant
}

func studentsDashboard(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	actor, _ := common.ActorFromBus(app, r.Context())
	kpis := getStudentKPIs(r.Context(), pool, actor)
	res, err := listStudents(r.Context(), pool, actor, ListParams{Page: 1, PageSize: 12})
	if err != nil {
		serverError(w, err)
		return
	}
	strengths, _ := batchStrengths(r.Context(), pool)
	rows := make([]fragments.StudentRowView, 0, len(res.Rows))
	for _, s := range res.Rows {
		rows = append(rows, toRowView(app, s))
	}
	stRows := make([]fragments.StrengthRowView, 0, len(strengths))
	for _, ss := range strengths {
		pct := 0.0
		if ss.Capacity > 0 {
			pct = float64(ss.Count) * 100.0 / float64(ss.Capacity)
			if pct > 100 {
				pct = 100
			}
		}
		stRows = append(stRows, fragments.StrengthRowView{
			BatchName:  ss.BatchName,
			Count:      strconv.Itoa(ss.Count),
			Capacity:   strconv.Itoa(ss.Capacity),
			PercentNum: fmt.Sprintf("%.1f", pct),
			BarColor:   common.ProgressColor(pct),
			Href:       routePath(app, nameList) + "?batch_id=" + strconv.FormatInt(ss.BatchID, 10),
		})
	}
	isPortal := common.IsStudentOrParent(actor.Role)
	title, sub := "Students", "Student directory, guardian contacts, academic records & fee history"
	if isPortal {
		title, sub = "My Student Portal", "Profiles, attendance, report cards & fee statements"
	}
	stats := []fragments.StatCard{
		{Label: "Students", Value: strconv.Itoa(kpis.TotalVisible), Sub: strconv.Itoa(kpis.ActiveCount) + " currently active", Accent: "#1e3a5f"},
		{Label: "New This Month", Value: strconv.Itoa(kpis.NewThisMonth), Sub: "Admissions recorded", Accent: "#0f766e"},
		{Label: "Portal Linked", Value: strconv.Itoa(kpis.UserLinked), Sub: strconv.Itoa(kpis.ParentLinked) + " parent accounts", Accent: "#4338ca"},
		{Label: "Batches", Value: strconv.Itoa(kpis.BatchCount), Sub: "Active batches", Accent: "#16a34a"},
	}
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   title,
		Sidebar: buildSidebar(app, "dashboard"),
		Crumbs:  []fragments.Crumb{{Label: "Dashboard", Href: "/dashboard"}, {Label: "Students"}},
		Main: fragments.DashboardPage(fragments.DashboardView{
			Title:       title,
			Subtitle:    sub,
			Stats:       stats,
			IsPortal:    isPortal,
			Students:    rows,
			Strengths:   stRows,
			CanManage:   canManage(app, actor),
			ViewAllHref: routePath(app, nameList),
			ExportHref:  routePath(app, nameExportCSV),
			CreateHref:  routePath(app, nameNew),
		}),
	})
}

func studentsList(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	actor, _ := common.ActorFromBus(app, r.Context())
	vals := common.RequestValues(r)
	batchID := parseInt64(vals.Get("batch_id"))
	status := strings.TrimSpace(vals.Get("status"))
	gender := strings.TrimSpace(vals.Get("gender"))
	query := strings.TrimSpace(vals.Get("q"))
	sortSpec := strings.TrimSpace(vals.Get("sort"))
	page := common.ParsePage(vals.Get("page"))
	pageSize := common.ParsePageSize(vals.Get("page_size"))
	colOpts, enabledCols, _ := webcomponents.ParseColumns(vals.Get("columns"), studentColumns)

	res, err := listStudents(r.Context(), pool, actor, ListParams{
		Query: query, BatchID: batchID, Status: status, Gender: gender, Sort: sortSpec, Page: page, PageSize: pageSize,
	})
	if err != nil {
		serverError(w, err)
		return
	}
	batchOptsRaw, _ := listBatchOptions(r.Context(), pool)
	batchOpts := []fragments.SelectOption{{Value: "", Label: "All Batches", Selected: batchID == 0}}
	for _, b := range batchOptsRaw {
		batchOpts = append(batchOpts, fragments.SelectOption{Value: strconv.FormatInt(b.ID, 10), Label: b.Label, Selected: b.ID == batchID})
	}
	rows := make([]fragments.StudentRowView, 0, len(res.Rows))
	for _, s := range res.Rows {
		rows = append(rows, toRowView(app, s))
	}
	base := routePath(app, nameList)
	prevHref, nextHref := "", ""
	if res.Page > 1 {
		prevHref = common.PageHref(base, vals, res.Page-1)
	}
	if res.Page < res.Pages {
		nextHref = common.PageHref(base, vals, res.Page+1)
	}
	exportURL := routePath(app, nameExportCSV)
	if enc := vals.Encode(); enc != "" {
		exportURL += "?" + enc
	}
	stNoHref, stNoDir := common.SortHref(base, vals, "student_no", sortSpec)
	rollHref, rollDir := common.SortHref(base, vals, "roll_no", sortSpec)
	nameHref, nameDir := common.SortHref(base, vals, "name", sortSpec)
	batchHref, batchDir := common.SortHref(base, vals, "batch", sortSpec)
	stHref, stDir := common.SortHref(base, vals, "status", sortSpec)

	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "All Students",
		Sidebar: buildSidebar(app, "list"),
		Crumbs:  []fragments.Crumb{{Label: "Students", Href: routePath(app, nameDashboard)}, {Label: "All Students"}},
		Main: fragments.ListPage(fragments.ListView{
			Action:        base,
			ExportHref:    exportURL,
			Query:         query,
			Status:        status,
			Gender:        gender,
			Sort:          sortSpec,
			Page:          res.Page,
			Pages:         res.Pages,
			PageSize:      pageSize,
			PrevHref:      prevHref,
			NextHref:      nextHref,
			Columns:       colOpts,
			Enabled:       enabledCols,
			Batches:       batchOpts,
			Rows:          rows,
			Total:         strconv.Itoa(res.Total),
			CanManage:     canManage(app, actor),
			CreateHref:    routePath(app, nameNew),
			SortStudentNo: fragments.SortHeader{Label: "Student No.", Href: stNoHref, Dir: stNoDir},
			SortRoll:      fragments.SortHeader{Label: "Roll", Href: rollHref, Dir: rollDir},
			SortName:      fragments.SortHeader{Label: "Student", Href: nameHref, Dir: nameDir},
			SortBatch:     fragments.SortHeader{Label: "Batch", Href: batchHref, Dir: batchDir},
			SortStatus:    fragments.SortHeader{Label: "Status", Href: stHref, Dir: stDir},
		}),
	})
}

func studentsExportCSV(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	actor, _ := common.ActorFromBus(app, r.Context())
	vals := common.RequestValues(r)
	res, err := listStudents(r.Context(), pool, actor, ListParams{
		Query:    strings.TrimSpace(vals.Get("q")),
		BatchID:  parseInt64(vals.Get("batch_id")),
		Status:   strings.TrimSpace(vals.Get("status")),
		Gender:   strings.TrimSpace(vals.Get("gender")),
		Sort:     strings.TrimSpace(vals.Get("sort")),
		Page:     1,
		PageSize: 1000,
	})
	if err != nil {
		serverError(w, err)
		return
	}
	csvRows := make([][]string, 0, len(res.Rows))
	for _, s := range res.Rows {
		csvRows = append(csvRows, []string{
			s.StudentNo, s.RollNo, s.FullName, s.CurrentBatchName, s.Gender, s.BloodGroup,
			StatusLabel(s.Status), s.GuardianName, s.GuardianPhone, s.GuardianEmail, s.City, s.State,
		})
	}
	_ = common.CSVResponse(w, "aravalli_students",
		[]string{"Student No", "Roll No", "Student Name", "Batch", "Gender", "Blood Group", "Status", "Guardian", "Phone", "Email", "City", "State"},
		csvRows)
}

func studentDetail(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	actor, _ := common.ActorFromBus(app, r.Context())
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	st, err := getStudentScoped(r.Context(), pool, id, actor)
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	records, _ := listAcademicRecords(r.Context(), pool, id)
	recViews := make([]fragments.AcademicRecordRowView, 0, len(records))
	for _, rec := range records {
		batchHref := ""
		if rec.BatchID > 0 {
			batchHref = "/dashboard/school/academics/batches/" + strconv.FormatInt(rec.BatchID, 10)
		}
		recViews = append(recViews, fragments.AcademicRecordRowView{
			SemesterName: rec.SemesterName,
			BatchName:    rec.BatchName,
			RollNo:       rec.RollNo,
			Status:       rec.Status,
			StatusStyle:  common.StatusBadgeStyle(rec.Status),
			BatchHref:    batchHref,
		})
	}
	userNames := common.UserNamesByID(r.Context(), pool, []int64{st.UserID, st.ParentUserID})

	var invoices []fragments.FeeInvoiceRowView
	var totalBilled float64
	if st.TransactingPartyID > 0 {
		rawInvs, _ := listFeeInvoicesForParty(r.Context(), pool, st.TransactingPartyID)
		showLink := canViewFinance(actor)
		for _, inv := range rawInvs {
			totalBilled += inv.Amount
			href := ""
			if showLink {
				href = "/dashboard/finance/invoices/posted/" + strconv.FormatInt(inv.ID, 10)
			}
			invoices = append(invoices, fragments.FeeInvoiceRowView{
				Number:      inv.Number,
				Date:        inv.Date,
				Amount:      common.FormatCurrencyIndian(int64(inv.Amount)),
				Status:      inv.Status,
				StatusStyle: common.StatusBadgeStyle(inv.Status),
				Remarks:     inv.Remarks,
				Href:        href,
			})
		}
	}

	var related []templ.Component
	for _, sec := range sortedRelatedSections(app) {
		if comp := sec.Load(r.Context(), r, id, actor); comp != nil {
			related = append(related, comp)
		}
	}
	idStr := strconv.FormatInt(id, 10)
	waMsg := fmt.Sprintf("Hello %s, regarding %s (%s, %s) at %s.", st.GuardianName, st.FullName, st.StudentNo, st.CurrentBatchName, common.SchoolName)
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   st.FullName,
		Sidebar: buildSidebar(app, "list"),
		Crumbs: []fragments.Crumb{
			{Label: "Students", Href: routePath(app, nameDashboard)},
			{Label: "All Students", Href: routePath(app, nameList)},
			{Label: st.FullName},
		},
		Main: fragments.DetailPage(fragments.DetailView{
			ID:               idStr,
			StudentNo:        st.StudentNo,
			RollNo:           st.RollNo,
			FullName:         st.FullName,
			Initials:         common.Initials(st.FullName),
			AvatarColor:      common.AvatarColor(st.FullName),
			DOB:              common.FormatDateIN(st.DOB),
			Gender:           st.Gender,
			BloodGroup:       st.BloodGroup,
			Status:           st.Status,
			StatusLabel:      StatusLabel(st.Status),
			StatusStyle:      common.StatusBadgeStyle(st.Status),
			AdmissionDate:    common.FormatDateIN(st.AdmissionDate),
			BatchName:        st.CurrentBatchName,
			BatchHref:        "/dashboard/school/academics/batches/" + strconv.FormatInt(st.CurrentBatchID, 10),
			SemesterName:     st.CurrentSemesterName,
			GuardianName:     st.GuardianName,
			GuardianRelation: st.GuardianRelation,
			GuardianPhone:    st.GuardianPhone,
			GuardianEmail:    st.GuardianEmail,
			WhatsAppURL:      common.WhatsAppURL(st.GuardianPhone, waMsg),
			Address:          strings.Trim(strings.Join([]string{st.Address, st.City, st.State, st.PinCode}, ", "), ", "),
			UserName:         userNames[st.UserID],
			ParentUserName:   userNames[st.ParentUserID],
			Remarks:          st.Remarks,
			CanManage:        canManage(app, actor),
			EditHref:         routePath(app, nameEdit, idStr),
			DeleteHref:       routePath(app, nameDeleteConfirm, idStr),
			AcademicRecords:  recViews,
			FeeInvoices:      invoices,
			TotalBilled:      common.FormatCurrencyIndian(int64(totalBilled)),
			Related:          related,
		}),
	})
}

func buildFormView(app *core.App, r *http.Request, method, action, title, cancel, deleteHref, errMsg string, cur Student, batchID int64) (fragments.FormView, error) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		return fragments.FormView{}, err
	}
	rawBatches, err := listBatchOptions(r.Context(), pool)
	if err != nil {
		return fragments.FormView{}, err
	}
	batchOpts := []fragments.SelectOption{{Value: "", Label: "— Select Batch —", Selected: batchID == 0}}
	for _, b := range rawBatches {
		batchOpts = append(batchOpts, fragments.SelectOption{Value: strconv.FormatInt(b.ID, 10), Label: b.Label, Selected: b.ID == batchID})
	}
	userOpts := []fragments.SelectOption{{Value: "", Label: "— None —", Selected: cur.UserID == 0}}
	for _, u := range listUserOptionsByRole(r.Context(), pool, common.RoleStudent) {
		userOpts = append(userOpts, fragments.SelectOption{Value: strconv.FormatInt(u.ID, 10), Label: u.Label, Selected: u.ID == cur.UserID})
	}
	parentOpts := []fragments.SelectOption{{Value: "", Label: "— None —", Selected: cur.ParentUserID == 0}}
	for _, u := range listUserOptionsByRole(r.Context(), pool, common.RoleParent) {
		parentOpts = append(parentOpts, fragments.SelectOption{Value: strconv.FormatInt(u.ID, 10), Label: u.Label, Selected: u.ID == cur.ParentUserID})
	}
	partyOpts := []fragments.SelectOption{{Value: "", Label: "— None —", Selected: cur.TransactingPartyID == 0}}
	for _, p := range listPartyOptions(r.Context(), pool) {
		partyOpts = append(partyOpts, fragments.SelectOption{Value: strconv.FormatInt(p.ID, 10), Label: p.Label, Selected: p.ID == cur.TransactingPartyID})
	}
	if cur.Status == "" {
		cur.Status = StatusActive
	}
	return fragments.FormView{
		Method:           method,
		Action:           action,
		Title:            title,
		Cancel:           cancel,
		DeleteHref:       deleteHref,
		Error:            errMsg,
		StudentNo:        cur.StudentNo,
		RollNo:           cur.RollNo,
		FirstName:        cur.FirstName,
		LastName:         cur.LastName,
		DOB:              common.FormatDateISO(cur.DOB),
		Gender:           cur.Gender,
		BloodGroup:       cur.BloodGroup,
		Status:           cur.Status,
		AdmissionDate:    common.FormatDateISO(cur.AdmissionDate),
		GuardianName:     cur.GuardianName,
		GuardianRelation: cur.GuardianRelation,
		GuardianPhone:    cur.GuardianPhone,
		GuardianEmail:    cur.GuardianEmail,
		Address:          cur.Address,
		City:             cur.City,
		State:            cur.State,
		PinCode:          cur.PinCode,
		Remarks:          cur.Remarks,
		Batches:          batchOpts,
		Users:            userOpts,
		ParentUsers:      parentOpts,
		FeeParties:       partyOpts,
	}, nil
}

func studentsNew(app *core.App, w http.ResponseWriter, r *http.Request) {
	fv, err := buildFormView(app, r, http.MethodPost, routePath(app, nameCreate), "Admit New Student", routePath(app, nameList), "", "", Student{}, 0)
	if err != nil {
		serverError(w, err)
		return
	}
	renderPage(app, w, r, http.StatusOK, fragments.Page{Title: "Admit Student", Sidebar: buildSidebar(app, "list"), Modal: true, Main: fragments.StudentForm(fv)})
}

func studentsCreate(app *core.App, w http.ResponseWriter, r *http.Request) {
	saveHandler(app, w, r, 0)
}

func studentEdit(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	actor, _ := common.ActorFromBus(app, r.Context())
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	st, err := getStudentScoped(r.Context(), pool, id, actor)
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	idStr := strconv.FormatInt(id, 10)
	fv, err := buildFormView(app, r, http.MethodPut, routePath(app, nameUpdate, idStr), "Edit "+st.FullName, routePath(app, nameDetail, idStr), routePath(app, nameDeleteConfirm, idStr), "", st, st.CurrentBatchID)
	if err != nil {
		serverError(w, err)
		return
	}
	renderPage(app, w, r, http.StatusOK, fragments.Page{Title: "Edit " + st.FullName, Sidebar: buildSidebar(app, "list"), Modal: true, Main: fragments.StudentForm(fv)})
}

func studentUpdate(app *core.App, w http.ResponseWriter, r *http.Request) {
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	saveHandler(app, w, r, id)
}

func saveHandler(app *core.App, w http.ResponseWriter, r *http.Request, id int64) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	actor, _ := common.ActorFromBus(app, r.Context())
	v := common.RequestValues(r)
	userID, _ := common.OptionalInt64(v.Get("user_id"))
	parentID, _ := common.OptionalInt64(v.Get("parent_user_id"))
	partyID, _ := common.OptionalInt64(v.Get("transacting_party_id"))
	sw := StudentWrite{
		StudentNo:          v.Get("student_no"),
		RollNo:             v.Get("roll_no"),
		FirstName:          v.Get("first_name"),
		LastName:           v.Get("last_name"),
		DOB:                v.Get("dob"),
		Gender:             v.Get("gender"),
		BloodGroup:         v.Get("blood_group"),
		Status:             v.Get("status"),
		AdmissionDate:      v.Get("admission_date"),
		GuardianName:       v.Get("guardian_name"),
		GuardianRelation:   v.Get("guardian_relation"),
		GuardianPhone:      v.Get("guardian_phone"),
		GuardianEmail:      v.Get("guardian_email"),
		Address:            v.Get("address"),
		City:               v.Get("city"),
		State:              v.Get("state"),
		PinCode:            v.Get("pin_code"),
		BatchID:            parseInt64(v.Get("batch_id")),
		UserID:             userID,
		ParentUserID:       parentID,
		TransactingPartyID: partyID,
		Remarks:            v.Get("remarks"),
	}
	st, err := saveStudent(r.Context(), pool, id, actor, sw)
	if err != nil {
		method, action, title, delHref := http.MethodPost, routePath(app, nameCreate), "Admit New Student", ""
		if id > 0 {
			idStr := strconv.FormatInt(id, 10)
			method, action, title = http.MethodPut, routePath(app, nameUpdate, idStr), "Edit Student"
			delHref = routePath(app, nameDeleteConfirm, idStr)
		}
		fv, _ := buildFormView(app, r, method, action, title, routePath(app, nameList), delHref, err.Error(), Student{
			StudentNo: sw.StudentNo, RollNo: sw.RollNo, FirstName: sw.FirstName, LastName: sw.LastName,
			Gender: sw.Gender, BloodGroup: sw.BloodGroup, Status: sw.Status,
			GuardianName: sw.GuardianName, GuardianRelation: sw.GuardianRelation, GuardianPhone: sw.GuardianPhone, GuardianEmail: sw.GuardianEmail,
			Address: sw.Address, City: sw.City, State: sw.State, PinCode: sw.PinCode, Remarks: sw.Remarks,
		}, sw.BatchID)
		renderPage(app, w, r, statusFor(err), fragments.Page{Title: title, Sidebar: buildSidebar(app, "list"), Main: fragments.StudentForm(fv)})
		return
	}
	http.Redirect(w, r, routePath(app, nameDetail, strconv.FormatInt(st.ID, 10)), http.StatusSeeOther)
}

func studentDeleteConfirm(app *core.App, w http.ResponseWriter, r *http.Request) {
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	idStr := strconv.FormatInt(id, 10)
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "Archive Student",
		Sidebar: buildSidebar(app, "list"),
		Modal:   true,
		Main: fragments.DeleteConfirm(fragments.DeleteConfirmView{
			Title:   "Archive Student",
			Message: "This soft-deletes the student from active directories while keeping attendance, marks, and invoices intact.",
			Action:  routePath(app, nameDelete, idStr),
			Cancel:  routePath(app, nameDetail, idStr),
		}),
	})
}

func studentDelete(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	if err := softDeleteStudent(r.Context(), pool, id); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, routePath(app, nameList), http.StatusSeeOther)
}

func toRowView(app *core.App, s Student) fragments.StudentRowView {
	idStr := strconv.FormatInt(s.ID, 10)
	return fragments.StudentRowView{
		ID:            idStr,
		StudentNo:     s.StudentNo,
		RollNo:        s.RollNo,
		FullName:      s.FullName,
		Initials:      common.Initials(s.FullName),
		AvatarColor:   common.AvatarColor(s.FullName),
		BatchName:     s.CurrentBatchName,
		BloodGroup:    s.BloodGroup,
		GuardianName:  s.GuardianName,
		GuardianPhone: s.GuardianPhone,
		WhatsAppURL:   common.WhatsAppURL(s.GuardianPhone, "Hello "+s.GuardianName+", regarding "+s.FullName+" at "+common.SchoolName+"."),
		Status:        s.Status,
		StatusLabel:   StatusLabel(s.Status),
		StatusStyle:   common.StatusBadgeStyle(s.Status),
		RowStyle:      common.RowAccentStyle(s.Status),
		Href:          routePath(app, nameDetail, idStr),
	}
}
