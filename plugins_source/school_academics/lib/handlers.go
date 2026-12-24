package lib

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/lariv-in/lariv/core"
	"github.com/lariv-in/lariv/plugins/school_academics/lib/fragments"
	common "github.com/lariv-in/lariv/plugins/school_common/lib"
	usersLib "github.com/lariv-in/lariv/plugins/users/lib"
)

func canManage(app *core.App, r *http.Request) bool {
	actor, ok := common.ActorFromBus(app, r.Context())
	if !ok {
		return false
	}
	return actor.Superuser || usersLib.Allowed(app, AllowManage, actor.Role)
}

func batchRowView(app *core.App, b BatchWithStats) fragments.BatchRowView {
	pct := 0.0
	if b.Capacity > 0 {
		pct = float64(b.Enrolled) * 100.0 / float64(b.Capacity)
		if pct > 100 {
			pct = 100
		}
	}
	idStr := strconv.FormatInt(b.ID, 10)
	return fragments.BatchRowView{
		ID:           idStr,
		SemesterName: b.SemesterName,
		ProgramName:  b.ProgramName,
		DisplayName:  b.DisplayName(),
		Code:         b.Code,
		Level:        b.Level,
		RoomNumber:   b.RoomNumber,
		Capacity:     strconv.Itoa(b.Capacity),
		Enrolled:     strconv.Itoa(b.Enrolled),
		OccupancyPct: fmt.Sprintf("%.0f%%", pct),
		OccupancyNum: fmt.Sprintf("%.1f", pct),
		BarColor:     common.ProgressColor(pct),
		ClassTeacher: b.ClassTeacherName,
		Initials:     common.Initials(b.ClassTeacherName),
		AvatarColor:  common.AvatarColor(b.ClassTeacherName),
		Href:         routePath(app, nameBatchDetail, idStr),
	}
}

func academicsDashboard(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	kpis := getAcademicKPIs(r.Context(), pool)
	batches, err := listBatches(r.Context(), pool, 0, "", "")
	if err != nil {
		serverError(w, err)
		return
	}
	rows := make([]fragments.BatchRowView, 0, len(batches))
	for _, b := range batches {
		rows = append(rows, batchRowView(app, b))
	}
	utilPct := 0.0
	if kpis.TotalCapacity > 0 {
		utilPct = float64(kpis.TotalEnrolled) * 100.0 / float64(kpis.TotalCapacity)
	}
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "Academics",
		Sidebar: buildSidebar(app, "dashboard"),
		Crumbs:  []fragments.Crumb{{Label: "Dashboard", Href: "/dashboard"}, {Label: "Academics"}},
		Main: fragments.DashboardPage(fragments.DashboardView{
			Stats: []fragments.StatCard{
				{Label: "Current Semester", Value: kpis.CurrentSemester, Sub: strconv.Itoa(kpis.ProgramsCount) + " programs", Accent: "#1e3a5f"},
				{Label: "Batches", Value: strconv.Itoa(kpis.BatchesCount), Sub: strconv.Itoa(kpis.TeachersCount) + " teachers", Accent: "#0f766e"},
				{Label: "Courses", Value: strconv.Itoa(kpis.CoursesCount), Sub: strconv.Itoa(kpis.TimetableSlots) + " timetable slots", Accent: "#4338ca"},
				{Label: "Seat Utilization", Value: common.FormatPercent(utilPct), Sub: fmt.Sprintf("%d / %d seats filled", kpis.TotalEnrolled, kpis.TotalCapacity), Accent: "#16a34a"},
			},
			Batches:       rows,
			CanManage:     canManage(app, r),
			NewBatchHref:  routePath(app, nameBatchesNew),
			NewCourseHref: routePath(app, nameCoursesNew),
			ProgramsHref:  routePath(app, nameProgramsList),
			SemestersHref: routePath(app, nameSemestersList),
			BatchesHref:   routePath(app, nameBatchesList),
			CoursesHref:   routePath(app, nameCoursesList),
			TeachersHref:  routePath(app, nameTeachersList),
		}),
	})
}

// ── Programs ──────────────────────────────────────────────────────────────────

func programsList(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	progs, err := listPrograms(r.Context(), pool)
	if err != nil {
		serverError(w, err)
		return
	}
	rows := make([]fragments.ProgramRowView, 0, len(progs))
	for _, p := range progs {
		idStr := strconv.FormatInt(p.ID, 10)
		rows = append(rows, fragments.ProgramRowView{
			ID:          idStr,
			Name:        p.Name,
			Code:        p.Code,
			Description: p.Description,
			EditHref:    routePath(app, nameProgramEdit, idStr),
			DeleteHref:  routePath(app, nameProgramDeleteConfirm, idStr),
		})
	}
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "Programs",
		Sidebar: buildSidebar(app, "programs"),
		Crumbs:  []fragments.Crumb{{Label: "Academics", Href: routePath(app, nameDashboard)}, {Label: "Programs"}},
		Main: fragments.ProgramsListPage(fragments.ProgramsListView{
			Rows:       rows,
			CanManage:  canManage(app, r),
			CreateHref: routePath(app, nameProgramsNew),
			Error:      r.URL.Query().Get("err"),
			Notice:     r.URL.Query().Get("notice"),
		}),
	})
}

func programsNew(app *core.App, w http.ResponseWriter, r *http.Request) {
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "New Program",
		Sidebar: buildSidebar(app, "programs"),
		Modal:   true,
		Main: fragments.ProgramForm(fragments.ProgramFormView{
			Method: http.MethodPost,
			Title:  "New Program",
			Action: routePath(app, nameProgramsCreate),
			Cancel: routePath(app, nameProgramsList),
		}),
	})
}

func programEdit(app *core.App, w http.ResponseWriter, r *http.Request) {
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
	p, err := getProgram(r.Context(), pool, id)
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	idStr := strconv.FormatInt(id, 10)
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "Edit " + p.Name,
		Sidebar: buildSidebar(app, "programs"),
		Modal:   true,
		Main: fragments.ProgramForm(fragments.ProgramFormView{
			Method:      http.MethodPut,
			Title:       "Edit " + p.Name,
			Action:      routePath(app, nameProgramUpdate, idStr),
			Cancel:      routePath(app, nameProgramsList),
			DeleteHref:  routePath(app, nameProgramDeleteConfirm, idStr),
			Name:        p.Name,
			Code:        p.Code,
			Description: p.Description,
		}),
	})
}

func programsCreate(app *core.App, w http.ResponseWriter, r *http.Request) {
	saveProgramHandler(app, w, r, 0)
}

func programUpdate(app *core.App, w http.ResponseWriter, r *http.Request) {
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	saveProgramHandler(app, w, r, id)
}

func saveProgramHandler(app *core.App, w http.ResponseWriter, r *http.Request, id int64) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	vals := common.RequestValues(r)
	_, err = saveProgram(r.Context(), pool, id, vals.Get("name"), vals.Get("code"), vals.Get("description"))
	if err != nil {
		method, action, title := http.MethodPost, routePath(app, nameProgramsCreate), "New Program"
		if id > 0 {
			idStr := strconv.FormatInt(id, 10)
			method, action, title = http.MethodPut, routePath(app, nameProgramUpdate, idStr), "Edit Program"
		}
		renderPage(app, w, r, statusFor(err), fragments.Page{
			Title:   title,
			Sidebar: buildSidebar(app, "programs"),
			Main: fragments.ProgramForm(fragments.ProgramFormView{
				Method:      method,
				Title:       title,
				Action:      action,
				Cancel:      routePath(app, nameProgramsList),
				Error:       err.Error(),
				Name:        vals.Get("name"),
				Code:        vals.Get("code"),
				Description: vals.Get("description"),
			}),
		})
		return
	}
	http.Redirect(w, r, routePath(app, nameProgramsList)+"?notice=Program+saved.", http.StatusSeeOther)
}

func programDeleteConfirm(app *core.App, w http.ResponseWriter, r *http.Request) {
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	idStr := strconv.FormatInt(id, 10)
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "Archive Program",
		Sidebar: buildSidebar(app, "programs"),
		Modal:   true,
		Main: fragments.DeleteConfirm(fragments.DeleteConfirmView{
			Title:   "Archive Program",
			Message: "This soft-deletes the program from active selectors.",
			Action:  routePath(app, nameProgramDelete, idStr),
			Cancel:  routePath(app, nameProgramsList),
		}),
	})
}

func programDelete(app *core.App, w http.ResponseWriter, r *http.Request) {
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
	if err := softDeleteProgram(r.Context(), pool, id); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, routePath(app, nameProgramsList)+"?notice=Program+archived.", http.StatusSeeOther)
}

// ── Semesters ─────────────────────────────────────────────────────────────────

func semestersList(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	sems, err := listSemesters(r.Context(), pool)
	if err != nil {
		serverError(w, err)
		return
	}
	rows := make([]fragments.SemesterRowView, 0, len(sems))
	for _, s := range sems {
		idStr := strconv.FormatInt(s.ID, 10)
		rows = append(rows, fragments.SemesterRowView{
			ID:             idStr,
			Name:           s.Name,
			Code:           s.Code,
			StartDate:      common.FormatDateIN(&s.StartAt),
			EndDate:        common.FormatDateIN(&s.EndAt),
			IsActive:       s.IsActive,
			IsCurrent:      s.IsCurrent,
			SetCurrentHref: routePath(app, nameSemesterSetCurrent, idStr),
			EditHref:       routePath(app, nameSemesterEdit, idStr),
			DeleteHref:     routePath(app, nameSemesterDeleteConf, idStr),
		})
	}
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "Semesters",
		Sidebar: buildSidebar(app, "semesters"),
		Crumbs:  []fragments.Crumb{{Label: "Academics", Href: routePath(app, nameDashboard)}, {Label: "Semesters"}},
		Main: fragments.SemestersListPage(fragments.SemestersListView{
			Rows:       rows,
			CanManage:  canManage(app, r),
			CreateHref: routePath(app, nameSemestersNew),
			Error:      r.URL.Query().Get("err"),
			Notice:     r.URL.Query().Get("notice"),
		}),
	})
}

func semestersNew(app *core.App, w http.ResponseWriter, r *http.Request) {
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "New Semester",
		Sidebar: buildSidebar(app, "semesters"),
		Modal:   true,
		Main: fragments.SemesterForm(fragments.SemesterFormView{
			Method:   http.MethodPost,
			Title:    "New Semester",
			Action:   routePath(app, nameSemestersCreate),
			Cancel:   routePath(app, nameSemestersList),
			IsActive: true,
		}),
	})
}

func semesterEdit(app *core.App, w http.ResponseWriter, r *http.Request) {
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
	s, err := getSemester(r.Context(), pool, id)
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	idStr := strconv.FormatInt(id, 10)
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "Edit " + s.Name,
		Sidebar: buildSidebar(app, "semesters"),
		Modal:   true,
		Main: fragments.SemesterForm(fragments.SemesterFormView{
			Method:     http.MethodPut,
			Title:      "Edit " + s.Name,
			Action:     routePath(app, nameSemesterUpdate, idStr),
			Cancel:     routePath(app, nameSemestersList),
			DeleteHref: routePath(app, nameSemesterDeleteConf, idStr),
			Name:       s.Name,
			Code:       s.Code,
			StartDate:  common.FormatDateISO(&s.StartAt),
			EndDate:    common.FormatDateISO(&s.EndAt),
			IsActive:   s.IsActive,
			IsCurrent:  s.IsCurrent,
		}),
	})
}

func semestersCreate(app *core.App, w http.ResponseWriter, r *http.Request) {
	saveSemesterHandler(app, w, r, 0)
}

func semesterUpdate(app *core.App, w http.ResponseWriter, r *http.Request) {
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	saveSemesterHandler(app, w, r, id)
}

func saveSemesterHandler(app *core.App, w http.ResponseWriter, r *http.Request, id int64) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	vals := common.RequestValues(r)
	isActive := vals.Get("is_active") == "on" || vals.Get("is_active") == "true" || vals.Get("is_active") == "1"
	isCurrent := vals.Get("is_current") == "on" || vals.Get("is_current") == "true" || vals.Get("is_current") == "1"
	_, err = saveSemester(r.Context(), pool, id, vals.Get("name"), vals.Get("code"), vals.Get("start_date"), vals.Get("end_date"), isActive, isCurrent)
	if err != nil {
		method, action, title := http.MethodPost, routePath(app, nameSemestersCreate), "New Semester"
		if id > 0 {
			idStr := strconv.FormatInt(id, 10)
			method, action, title = http.MethodPut, routePath(app, nameSemesterUpdate, idStr), "Edit Semester"
		}
		renderPage(app, w, r, statusFor(err), fragments.Page{
			Title:   title,
			Sidebar: buildSidebar(app, "semesters"),
			Main: fragments.SemesterForm(fragments.SemesterFormView{
				Method:    method,
				Title:     title,
				Action:    action,
				Cancel:    routePath(app, nameSemestersList),
				Error:     err.Error(),
				Name:      vals.Get("name"),
				Code:      vals.Get("code"),
				StartDate: vals.Get("start_date"),
				EndDate:   vals.Get("end_date"),
				IsActive:  isActive,
				IsCurrent: isCurrent,
			}),
		})
		return
	}
	http.Redirect(w, r, routePath(app, nameSemestersList)+"?notice=Semester+saved.", http.StatusSeeOther)
}

func semesterDeleteConfirm(app *core.App, w http.ResponseWriter, r *http.Request) {
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	idStr := strconv.FormatInt(id, 10)
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "Archive Semester",
		Sidebar: buildSidebar(app, "semesters"),
		Modal:   true,
		Main: fragments.DeleteConfirm(fragments.DeleteConfirmView{
			Title:   "Archive Semester",
			Message: "This removes the semester from active selectors. Existing records remain safe.",
			Action:  routePath(app, nameSemesterDelete, idStr),
			Cancel:  routePath(app, nameSemestersList),
		}),
	})
}

func semesterDelete(app *core.App, w http.ResponseWriter, r *http.Request) {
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
	if err := softDeleteSemester(r.Context(), pool, id); err != nil {
		http.Redirect(w, r, routePath(app, nameSemestersList)+"?err="+strings.ReplaceAll(err.Error(), " ", "+"), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, routePath(app, nameSemestersList)+"?notice=Semester+archived.", http.StatusSeeOther)
}

func semesterSetCurrent(app *core.App, w http.ResponseWriter, r *http.Request) {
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
	if err := setCurrentSemester(r.Context(), pool, id); err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	http.Redirect(w, r, routePath(app, nameSemestersList)+"?notice=Current+semester+updated.", http.StatusSeeOther)
}

// ── Teachers ──────────────────────────────────────────────────────────────────

func teachersList(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	vals := common.RequestValues(r)
	q := strings.TrimSpace(vals.Get("q"))
	sortSpec := strings.TrimSpace(vals.Get("sort"))
	teachers, err := listTeachers(r.Context(), pool, q, sortSpec)
	if err != nil {
		serverError(w, err)
		return
	}
	rows := make([]fragments.TeacherRowView, 0, len(teachers))
	for _, t := range teachers {
		idStr := strconv.FormatInt(t.ID, 10)
		rows = append(rows, fragments.TeacherRowView{
			ID:             idStr,
			Code:           t.Code,
			Name:           t.UserName,
			Email:          t.UserEmail,
			Qualifications: t.Qualifications,
			Initials:       common.Initials(t.UserName),
			AvatarColor:    common.AvatarColor(t.UserName),
			Href:           routePath(app, nameTeacherDetail, idStr),
			EditHref:       routePath(app, nameTeacherEdit, idStr),
			DeleteHref:     routePath(app, nameTeacherDeleteConfirm, idStr),
		})
	}
	base := routePath(app, nameTeachersList)
	codeHref, codeDir := common.SortHref(base, vals, "code", sortSpec)
	nameHref, nameDir := common.SortHref(base, vals, "name", sortSpec)
	emailHref, emailDir := common.SortHref(base, vals, "email", sortSpec)
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "Teachers",
		Sidebar: buildSidebar(app, "teachers"),
		Crumbs:  []fragments.Crumb{{Label: "Academics", Href: routePath(app, nameDashboard)}, {Label: "Teachers"}},
		Main: fragments.TeachersListPage(fragments.TeachersListView{
			Action:     base,
			Query:      q,
			Sort:       sortSpec,
			Rows:       rows,
			Total:      strconv.Itoa(len(rows)),
			CanManage:  canManage(app, r),
			CreateHref: routePath(app, nameTeachersNew),
			SortCode:   fragments.SortHeader{Label: "Code", Href: codeHref, Dir: codeDir},
			SortName:   fragments.SortHeader{Label: "Name", Href: nameHref, Dir: nameDir},
			SortEmail:  fragments.SortHeader{Label: "Email", Href: emailHref, Dir: emailDir},
		}),
	})
}

func buildTeacherForm(app *core.App, r *http.Request, method, action, title, cancel, deleteHref, errMsg string, cur Teacher) (fragments.TeacherFormView, error) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		return fragments.TeacherFormView{}, err
	}
	users, err := listStaffUserOptions(r.Context(), pool)
	if err != nil {
		return fragments.TeacherFormView{}, err
	}
	userOpts := []fragments.SelectOption{{Value: "", Label: "— Select User —", Selected: cur.UserID == 0}}
	for _, u := range users {
		userOpts = append(userOpts, fragments.SelectOption{Value: strconv.FormatInt(u.ID, 10), Label: u.Name, Selected: u.ID == cur.UserID})
	}
	return fragments.TeacherFormView{
		Method:         method,
		Title:          title,
		Action:         action,
		Cancel:         cancel,
		DeleteHref:     deleteHref,
		Error:          errMsg,
		Code:           cur.Code,
		Qualifications: cur.Qualifications,
		UserOptions:    userOpts,
	}, nil
}

func teachersNew(app *core.App, w http.ResponseWriter, r *http.Request) {
	fv, err := buildTeacherForm(app, r, http.MethodPost, routePath(app, nameTeachersCreate), "New Teacher", routePath(app, nameTeachersList), "", "", Teacher{})
	if err != nil {
		serverError(w, err)
		return
	}
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "New Teacher",
		Sidebar: buildSidebar(app, "teachers"),
		Modal:   true,
		Main:    fragments.TeacherForm(fv),
	})
}

func teacherEdit(app *core.App, w http.ResponseWriter, r *http.Request) {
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
	t, err := getTeacher(r.Context(), pool, id)
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	idStr := strconv.FormatInt(id, 10)
	fv, err := buildTeacherForm(app, r, http.MethodPut, routePath(app, nameTeacherUpdate, idStr), "Edit "+t.UserName, routePath(app, nameTeacherDetail, idStr), routePath(app, nameTeacherDeleteConfirm, idStr), "", t)
	if err != nil {
		serverError(w, err)
		return
	}
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "Edit " + t.UserName,
		Sidebar: buildSidebar(app, "teachers"),
		Modal:   true,
		Main:    fragments.TeacherForm(fv),
	})
}

func teachersCreate(app *core.App, w http.ResponseWriter, r *http.Request) {
	saveTeacherHandler(app, w, r, 0)
}

func teacherUpdate(app *core.App, w http.ResponseWriter, r *http.Request) {
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	saveTeacherHandler(app, w, r, id)
}

func saveTeacherHandler(app *core.App, w http.ResponseWriter, r *http.Request, id int64) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	vals := common.RequestValues(r)
	userID, _ := strconv.ParseInt(vals.Get("user_id"), 10, 64)
	t, err := saveTeacher(r.Context(), pool, id, userID, vals.Get("code"), vals.Get("qualifications"))
	if err != nil {
		method, action, title, delHref := http.MethodPost, routePath(app, nameTeachersCreate), "New Teacher", ""
		if id > 0 {
			idStr := strconv.FormatInt(id, 10)
			method, action, title = http.MethodPut, routePath(app, nameTeacherUpdate, idStr), "Edit Teacher"
			delHref = routePath(app, nameTeacherDeleteConfirm, idStr)
		}
		fv, _ := buildTeacherForm(app, r, method, action, title, routePath(app, nameTeachersList), delHref, err.Error(), Teacher{
			ID: id, UserID: userID, Code: vals.Get("code"), Qualifications: vals.Get("qualifications"),
		})
		renderPage(app, w, r, statusFor(err), fragments.Page{Title: title, Sidebar: buildSidebar(app, "teachers"), Main: fragments.TeacherForm(fv)})
		return
	}
	http.Redirect(w, r, routePath(app, nameTeacherDetail, strconv.FormatInt(t.ID, 10)), http.StatusSeeOther)
}

func teacherDetail(app *core.App, w http.ResponseWriter, r *http.Request) {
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
	t, err := getTeacher(r.Context(), pool, id)
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	batches, _ := listTeacherBatches(r.Context(), pool, id)
	courses, _ := listTeacherCourses(r.Context(), pool, id)
	batchViews := make([]fragments.BatchRowView, 0, len(batches))
	for _, b := range batches {
		bid := strconv.FormatInt(b.ID, 10)
		batchViews = append(batchViews, fragments.BatchRowView{
			ID: bid, SemesterName: b.SemesterName, ProgramName: b.ProgramName,
			DisplayName: b.DisplayName(), Code: b.Code, Level: b.Level,
			RoomNumber: b.RoomNumber, Href: routePath(app, nameBatchDetail, bid),
		})
	}
	courseViews := make([]fragments.CourseRowView, 0, len(courses))
	for _, c := range courses {
		cid := strconv.FormatInt(c.ID, 10)
		kind := "Core"
		if c.IsElective {
			kind = "Elective"
		}
		courseViews = append(courseViews, fragments.CourseRowView{
			ID: cid, Code: c.Code, Name: c.Name, Level: c.Level, Subject: c.Subject,
			Color: common.SubjectColor(c.Code), Department: c.Department,
			Type: kind, TypeStyle: common.StatusBadgeStyle(kind),
			MaxMarks: common.FormatMarksString(c.MaxMarks),
		})
	}
	idStr := strconv.FormatInt(id, 10)
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   t.UserName,
		Sidebar: buildSidebar(app, "teachers"),
		Crumbs: []fragments.Crumb{
			{Label: "Academics", Href: routePath(app, nameDashboard)},
			{Label: "Teachers", Href: routePath(app, nameTeachersList)},
			{Label: t.UserName},
		},
		Main: fragments.TeacherDetailPage(fragments.TeacherDetailView{
			ID:             idStr,
			Code:           t.Code,
			Name:           t.UserName,
			Email:          t.UserEmail,
			Qualifications: t.Qualifications,
			Initials:       common.Initials(t.UserName),
			AvatarColor:    common.AvatarColor(t.UserName),
			CanManage:      canManage(app, r),
			EditHref:       routePath(app, nameTeacherEdit, idStr),
			DeleteHref:     routePath(app, nameTeacherDeleteConfirm, idStr),
			Batches:        batchViews,
			Courses:        courseViews,
		}),
	})
}

func teacherDeleteConfirm(app *core.App, w http.ResponseWriter, r *http.Request) {
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	idStr := strconv.FormatInt(id, 10)
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "Archive Teacher",
		Sidebar: buildSidebar(app, "teachers"),
		Modal:   true,
		Main: fragments.DeleteConfirm(fragments.DeleteConfirmView{
			Title:   "Archive Teacher",
			Message: "This soft-deletes the teacher profile while preserving linked user and historical records.",
			Action:  routePath(app, nameTeacherDelete, idStr),
			Cancel:  routePath(app, nameTeacherDetail, idStr),
		}),
	})
}

func teacherDelete(app *core.App, w http.ResponseWriter, r *http.Request) {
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
	if err := softDeleteTeacher(r.Context(), pool, id); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, routePath(app, nameTeachersList), http.StatusSeeOther)
}

// ── Batches ───────────────────────────────────────────────────────────────────

func batchesList(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	vals := common.RequestValues(r)
	q := strings.TrimSpace(vals.Get("q"))
	sortSpec := strings.TrimSpace(vals.Get("sort"))
	semesterID, _ := strconv.ParseInt(vals.Get("semester_id"), 10, 64)
	batches, err := listBatches(r.Context(), pool, semesterID, q, sortSpec)
	if err != nil {
		serverError(w, err)
		return
	}
	sems, _ := listSemesters(r.Context(), pool)
	semOpts := []fragments.SelectOption{{Value: "", Label: "All Semesters", Selected: semesterID == 0}}
	for _, s := range sems {
		semOpts = append(semOpts, fragments.SelectOption{Value: strconv.FormatInt(s.ID, 10), Label: s.Name, Selected: s.ID == semesterID})
	}
	rows := make([]fragments.BatchRowView, 0, len(batches))
	for _, b := range batches {
		rows = append(rows, batchRowView(app, b))
	}
	base := routePath(app, nameBatchesList)
	nameHref, nameDir := common.SortHref(base, vals, "name", sortSpec)
	roomHref, roomDir := common.SortHref(base, vals, "room", sortSpec)
	enrHref, enrDir := common.SortHref(base, vals, "enrolled", sortSpec)
	tHref, tDir := common.SortHref(base, vals, "teacher", sortSpec)
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "Batches",
		Sidebar: buildSidebar(app, "batches"),
		Crumbs:  []fragments.Crumb{{Label: "Academics", Href: routePath(app, nameDashboard)}, {Label: "Batches"}},
		Main: fragments.BatchesListPage(fragments.BatchesListView{
			Action:          base,
			Query:           q,
			Sort:            sortSpec,
			SemesterOptions: semOpts,
			Rows:            rows,
			Total:           strconv.Itoa(len(rows)),
			CanManage:       canManage(app, r),
			CreateHref:      routePath(app, nameBatchesNew),
			SortName:        fragments.SortHeader{Label: "Batch", Href: nameHref, Dir: nameDir},
			SortRoom:        fragments.SortHeader{Label: "Room", Href: roomHref, Dir: roomDir},
			SortEnrolled:    fragments.SortHeader{Label: "Enrollment", Href: enrHref, Dir: enrDir},
			SortTeacher:     fragments.SortHeader{Label: "Class Teacher", Href: tHref, Dir: tDir},
		}),
	})
}

func buildBatchForm(app *core.App, r *http.Request, method, action, title, cancel, deleteHref, errMsg string, cur Batch) (fragments.BatchFormView, error) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		return fragments.BatchFormView{}, err
	}
	sems, err := listSemesters(r.Context(), pool)
	if err != nil {
		return fragments.BatchFormView{}, err
	}
	progs, _ := listPrograms(r.Context(), pool)
	teachers, err := listTeacherOptions(r.Context(), pool)
	if err != nil {
		return fragments.BatchFormView{}, err
	}
	semOpts := make([]fragments.SelectOption, 0, len(sems))
	for _, s := range sems {
		sel := s.ID == cur.SemesterID || (cur.SemesterID == 0 && s.IsCurrent)
		semOpts = append(semOpts, fragments.SelectOption{Value: strconv.FormatInt(s.ID, 10), Label: s.Name, Selected: sel})
	}
	progOpts := []fragments.SelectOption{{Value: "", Label: "— None —", Selected: cur.ProgramID == 0}}
	for _, p := range progs {
		progOpts = append(progOpts, fragments.SelectOption{Value: strconv.FormatInt(p.ID, 10), Label: p.Name + " (" + p.Code + ")", Selected: p.ID == cur.ProgramID})
	}
	teacherOpts := []fragments.SelectOption{{Value: "", Label: "— Unassigned —", Selected: cur.ClassTeacherID == 0}}
	for _, t := range teachers {
		teacherOpts = append(teacherOpts, fragments.SelectOption{Value: strconv.FormatInt(t.ID, 10), Label: t.Name + " (" + t.Code + ")", Selected: t.ID == cur.ClassTeacherID})
	}
	capStr := "40"
	if cur.Capacity > 0 {
		capStr = strconv.Itoa(cur.Capacity)
	}
	periodsStr := strconv.Itoa(DefaultPeriodsPerDay)
	if cur.PeriodsPerDay > 0 {
		periodsStr = strconv.Itoa(cur.PeriodsPerDay)
	}
	gradeStr := "1"
	if cur.GradeLevel >= 0 && cur.ID > 0 {
		gradeStr = strconv.Itoa(cur.GradeLevel)
	}
	return fragments.BatchFormView{
		Method:        method,
		Action:        action,
		Title:         title,
		Cancel:        cancel,
		DeleteHref:    deleteHref,
		Error:         errMsg,
		Name:          cur.Name,
		Code:          cur.Code,
		Level:         cur.Level,
		Description:   cur.Description,
		GradeLevel:    gradeStr,
		RoomNumber:    cur.RoomNumber,
		Capacity:      capStr,
		PeriodsPerDay: periodsStr,
		IsActive:      cur.IsActive,
		Semesters:     semOpts,
		Programs:      progOpts,
		Teachers:      teacherOpts,
	}, nil
}

func batchesNew(app *core.App, w http.ResponseWriter, r *http.Request) {
	fv, err := buildBatchForm(app, r, http.MethodPost, routePath(app, nameBatchesCreate), "New Batch", routePath(app, nameBatchesList), "", "", Batch{IsActive: true})
	if err != nil {
		serverError(w, err)
		return
	}
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "New Batch",
		Sidebar: buildSidebar(app, "batches"),
		Modal:   true,
		Main:    fragments.BatchForm(fv),
	})
}

func batchesCreate(app *core.App, w http.ResponseWriter, r *http.Request) {
	saveBatchHandler(app, w, r, 0)
}

func batchUpdate(app *core.App, w http.ResponseWriter, r *http.Request) {
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	saveBatchHandler(app, w, r, id)
}

func parsePeriodsPerDay(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return DefaultPeriodsPerDay, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < MinPeriodsPerDay || n > MaxPeriodsPerDay {
		return 0, common.ValidationError{Message: fmt.Sprintf("Periods per day must be between %d and %d.", MinPeriodsPerDay, MaxPeriodsPerDay)}
	}
	return n, nil
}

func saveBatchHandler(app *core.App, w http.ResponseWriter, r *http.Request, id int64) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	vals := common.RequestValues(r)
	semesterID, _ := strconv.ParseInt(vals.Get("semester_id"), 10, 64)
	programID, _ := common.OptionalInt64(vals.Get("program_id"))
	grade, _ := strconv.Atoi(vals.Get("grade_level"))
	capacity, _ := strconv.Atoi(vals.Get("capacity"))
	classTeacherID, err := common.OptionalInt64(vals.Get("class_teacher_id"))
	if err != nil {
		classTeacherID = nil
	}
	isActive := vals.Get("is_active") == "on" || vals.Get("is_active") == "true" || vals.Get("is_active") == "1"
	periodsPerDay, err := parsePeriodsPerDay(vals.Get("periods_per_day"))
	var b Batch
	if err == nil {
		b, err = saveBatch(r.Context(), pool, id, semesterID, programID, grade, vals.Get("name"), vals.Get("code"), vals.Get("level"), vals.Get("description"), vals.Get("room_number"), capacity, periodsPerDay, isActive, classTeacherID)
	}
	if err != nil {
		method, action, title, delHref := http.MethodPost, routePath(app, nameBatchesCreate), "New Batch", ""
		if id > 0 {
			idStr := strconv.FormatInt(id, 10)
			method, action, title = http.MethodPut, routePath(app, nameBatchUpdate, idStr), "Edit Batch"
			delHref = routePath(app, nameBatchDeleteConfirm, idStr)
		}
		var curProgID, curTeacherID int64
		if programID != nil {
			curProgID = *programID
		}
		if classTeacherID != nil {
			curTeacherID = *classTeacherID
		}
		fv, _ := buildBatchForm(app, r, method, action, title, routePath(app, nameBatchesList), delHref, err.Error(), Batch{
			ID: id, SemesterID: semesterID, ProgramID: curProgID, GradeLevel: grade,
			Name: vals.Get("name"), Code: vals.Get("code"), Level: vals.Get("level"),
			Description: vals.Get("description"), RoomNumber: vals.Get("room_number"),
			Capacity: capacity, PeriodsPerDay: periodsPerDay, IsActive: isActive, ClassTeacherID: curTeacherID,
		})
		renderPage(app, w, r, statusFor(err), fragments.Page{Title: title, Sidebar: buildSidebar(app, "batches"), Main: fragments.BatchForm(fv)})
		return
	}
	http.Redirect(w, r, routePath(app, nameBatchDetail, strconv.FormatInt(b.ID, 10)), http.StatusSeeOther)
}

func batchEdit(app *core.App, w http.ResponseWriter, r *http.Request) {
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
	b, err := getBatch(r.Context(), pool, id)
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	idStr := strconv.FormatInt(id, 10)
	fv, err := buildBatchForm(app, r, http.MethodPut, routePath(app, nameBatchUpdate, idStr), "Edit "+b.DisplayName(), routePath(app, nameBatchDetail, idStr), routePath(app, nameBatchDeleteConfirm, idStr), "", b)
	if err != nil {
		serverError(w, err)
		return
	}
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "Edit " + b.DisplayName(),
		Sidebar: buildSidebar(app, "batches"),
		Modal:   true,
		Main:    fragments.BatchForm(fv),
	})
}

func batchDeleteConfirm(app *core.App, w http.ResponseWriter, r *http.Request) {
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	idStr := strconv.FormatInt(id, 10)
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "Archive Batch",
		Sidebar: buildSidebar(app, "batches"),
		Modal:   true,
		Main: fragments.DeleteConfirm(fragments.DeleteConfirmView{
			Title:   "Archive Batch",
			Message: "This soft-deletes the batch from active rosters while preserving historical attendance and marks.",
			Action:  routePath(app, nameBatchDelete, idStr),
			Cancel:  routePath(app, nameBatchDetail, idStr),
		}),
	})
}

func batchDelete(app *core.App, w http.ResponseWriter, r *http.Request) {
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
	if err := softDeleteBatch(r.Context(), pool, id); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, routePath(app, nameBatchesList), http.StatusSeeOther)
}

func batchDetail(app *core.App, w http.ResponseWriter, r *http.Request) {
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
	b, err := getBatch(r.Context(), pool, id)
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	assigned, _ := listBatchCourses(r.Context(), pool, id)
	batchTeachers, _ := listBatchTeachers(r.Context(), pool, id)
	allCourses, _ := listCourses(r.Context(), pool, "", "", "", "")
	teachers, _ := listTeacherOptions(r.Context(), pool)
	slots, _ := listTimetable(r.Context(), pool, id)
	roster, _ := listBatchEnrolledStudents(r.Context(), pool, id)

	idStr := strconv.FormatInt(id, 10)
	courseRows := make([]fragments.BatchCourseRowView, 0, len(assigned))
	for _, a := range assigned {
		courseRows = append(courseRows, fragments.BatchCourseRowView{
			ID:             strconv.FormatInt(a.ID, 10),
			CourseCode:     a.CourseCode,
			CourseName:     a.CourseName,
			Color:          common.SubjectColor(a.CourseCode),
			TeacherName:    a.TeacherName,
			PeriodsPerWeek: strconv.Itoa(a.PeriodsPerWeek),
			DeleteHref:     routePath(app, nameBatchCourseDelete, idStr, strconv.FormatInt(a.ID, 10)),
		})
	}
	teacherRows := make([]fragments.BatchTeacherRowView, 0, len(batchTeachers))
	for _, bt := range batchTeachers {
		tid := strconv.FormatInt(bt.TeacherID, 10)
		teacherRows = append(teacherRows, fragments.BatchTeacherRowView{
			TeacherID:      tid,
			TeacherCode:    bt.TeacherCode,
			TeacherName:    bt.TeacherName,
			Qualifications: bt.Qualifications,
			Href:           routePath(app, nameTeacherDetail, tid),
			DeleteHref:     routePath(app, nameBatchTeacherDelete, idStr, tid),
		})
	}
	courseOpts := make([]fragments.SelectOption, 0, len(allCourses))
	for _, c := range allCourses {
		courseOpts = append(courseOpts, fragments.SelectOption{Value: strconv.FormatInt(c.ID, 10), Label: c.Code + " — " + c.Name})
	}
	teacherOpts := []fragments.SelectOption{{Value: "", Label: "— Unassigned —"}}
	for _, t := range teachers {
		teacherOpts = append(teacherOpts, fragments.SelectOption{Value: strconv.FormatInt(t.ID, 10), Label: t.Name + " (" + t.Code + ")"})
	}

	slotMap := map[string]TimetableSlot{}
	maxPeriod := b.PeriodsPerDay
	if maxPeriod < MinPeriodsPerDay || maxPeriod > MaxPeriodsPerDay {
		maxPeriod = DefaultPeriodsPerDay
	}
	hiddenSlots := 0
	for _, sl := range slots {
		slotMap[fmt.Sprintf("%d:%d", sl.DayOfWeek, sl.PeriodNo)] = sl
		if sl.PeriodNo > maxPeriod {
			hiddenSlots++
		}
	}
	hiddenSlotsNote := ""
	if hiddenSlots > 0 {
		hiddenSlotsNote = fmt.Sprintf("%d scheduled slot(s) beyond Period %d are hidden. Increase periods/day to view them.", hiddenSlots, maxPeriod)
	}
	periodHeaders := make([]string, 0, maxPeriod)
	for p := 1; p <= maxPeriod; p++ {
		periodHeaders = append(periodHeaders, "Period "+strconv.Itoa(p))
	}
	editBase := routePath(app, nameTimetableEdit, idStr)
	matrix := make([]fragments.TimetableDayRow, 0, 6)
	for d := 1; d <= 6; d++ {
		cells := make([]fragments.TimetableCell, 0, maxPeriod)
		for p := 1; p <= maxPeriod; p++ {
			editHref := fmt.Sprintf("%s?day=%d&period=%d", editBase, d, p)
			if sl, ok := slotMap[fmt.Sprintf("%d:%d", d, p)]; ok {
				cells = append(cells, fragments.TimetableCell{
					Filled:     true,
					CourseCode: sl.CourseCode,
					CourseName: sl.CourseName,
					Teacher:    sl.TeacherName,
					TimeRange:  sl.StartTime + "–" + sl.EndTime,
					Room:       sl.RoomNumber,
					Color:      common.SubjectColor(sl.CourseCode),
					EditHref:   editHref,
				})
			} else {
				cells = append(cells, fragments.TimetableCell{Filled: false, EditHref: editHref})
			}
		}
		matrix = append(matrix, fragments.TimetableDayRow{DayName: common.DayOfWeekName(d)[:3], Cells: cells})
	}

	rosterViews := make([]fragments.EnrolledStudentView, 0, len(roster))
	for _, st := range roster {
		attLabel := "—"
		attColor := "#64748b"
		if st.AttDays > 0 {
			attLabel = common.FormatPercent(st.AttPercent)
			attColor = common.ProgressColor(st.AttPercent)
		}
		rosterViews = append(rosterViews, fragments.EnrolledStudentView{
			RollNo:      st.RollNo,
			StudentNo:   st.StudentNo,
			FullName:    st.FullName,
			Initials:    common.Initials(st.FullName),
			AvatarColor: common.AvatarColor(st.FullName),
			Status:      st.Status,
			StatusStyle: common.StatusBadgeStyle(st.Status),
			AttLabel:    attLabel,
			AttColor:    attColor,
			Href:        "/dashboard/school/students/" + strconv.FormatInt(st.StudentID, 10),
		})
	}

	occPct := 0.0
	if b.Capacity > 0 {
		occPct = float64(len(roster)) * 100.0 / float64(b.Capacity)
	}

	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   b.DisplayName(),
		Sidebar: buildSidebar(app, "batches"),
		Crumbs: []fragments.Crumb{
			{Label: "Academics", Href: routePath(app, nameDashboard)},
			{Label: "Batches", Href: routePath(app, nameBatchesList)},
			{Label: b.DisplayName()},
		},
		Main: fragments.BatchDetailPage(fragments.BatchDetailView{
			ID:              idStr,
			DisplayName:     b.DisplayName(),
			SemesterName:    b.SemesterName,
			ProgramName:     b.ProgramName,
			Level:           b.Level,
			Description:     b.Description,
			RoomNumber:      b.RoomNumber,
			Capacity:        strconv.Itoa(b.Capacity),
			EnrolledCount:   strconv.Itoa(len(roster)),
			OccupancyLabel:  common.FormatPercent(occPct),
			OccupancyColor:  common.ProgressColor(occPct),
			ClassTeacher:    b.ClassTeacherName,
			CanManage:       canManage(app, r),
			EditHref:        routePath(app, nameBatchEdit, idStr),
			DeleteHref:      routePath(app, nameBatchDeleteConfirm, idStr),
			AttendanceHref:  "/dashboard/school/attendance/register?batch_id=" + idStr,
			StudentsHref:    "/dashboard/school/students/list?batch_id=" + idStr,
			AddCourseHref:   routePath(app, nameBatchCourseAdd, idStr),
			AddTeacherHref:  routePath(app, nameBatchTeacherAdd, idStr),
			Courses:         courseRows,
			Teachers:        teacherRows,
			CourseOptions:   courseOpts,
			TeacherOptions:  teacherOpts,
			PeriodsPerDay:   strconv.Itoa(maxPeriod),
			HiddenSlotsNote: hiddenSlotsNote,
			PeriodHeaders:   periodHeaders,
			Matrix:          matrix,
			Roster:          rosterViews,
		}),
	})
}

func timetableEdit(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	batchID, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	day, _ := strconv.Atoi(r.URL.Query().Get("day"))
	period, _ := strconv.Atoi(r.URL.Query().Get("period"))
	if day < 1 || day > 6 {
		day = 1
	}
	if period < MinPeriodsPerDay || period > MaxPeriodsPerDay {
		period = 1
	}
	b, err := getBatch(r.Context(), pool, batchID)
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	slots, _ := listTimetable(r.Context(), pool, batchID)
	var cur TimetableSlot
	for _, sl := range slots {
		if sl.DayOfWeek == day && sl.PeriodNo == period {
			cur = sl
			break
		}
	}
	if cur.StartTime == "" {
		defaults := [][2]string{
			{"08:00", "08:45"}, {"08:45", "09:30"}, {"09:45", "10:30"}, {"10:30", "11:15"},
			{"11:15", "12:00"}, {"12:00", "12:45"}, {"13:00", "13:45"}, {"13:45", "14:30"},
			{"14:30", "15:15"}, {"15:15", "16:00"}, {"16:00", "16:45"}, {"16:45", "17:30"},
		}
		if period-1 < len(defaults) {
			cur.StartTime, cur.EndTime = defaults[period-1][0], defaults[period-1][1]
		} else {
			cur.StartTime, cur.EndTime = "13:00", "13:45"
		}
	}
	if cur.RoomNumber == "" {
		cur.RoomNumber = b.RoomNumber
	}
	allCourses, _ := listCourses(r.Context(), pool, "", "", "", "")
	teachers, _ := listTeacherOptions(r.Context(), pool)
	courseOpts := []fragments.SelectOption{{Value: "", Label: "— Free Period —", Selected: cur.CourseID == 0}}
	for _, c := range allCourses {
		courseOpts = append(courseOpts, fragments.SelectOption{Value: strconv.FormatInt(c.ID, 10), Label: c.Code + " — " + c.Name, Selected: c.ID == cur.CourseID})
	}
	teacherOpts := []fragments.SelectOption{{Value: "", Label: "— Unassigned —", Selected: cur.TeacherID == 0}}
	for _, t := range teachers {
		teacherOpts = append(teacherOpts, fragments.SelectOption{Value: strconv.FormatInt(t.ID, 10), Label: t.Name + " (" + t.Code + ")", Selected: t.ID == cur.TeacherID})
	}
	idStr := strconv.FormatInt(batchID, 10)
	clearHref := ""
	if cur.ID > 0 {
		clearHref = fmt.Sprintf("%s?day=%d&period=%d", routePath(app, nameTimetableDelete, idStr), day, period)
	}
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   fmt.Sprintf("%s P%d — %s", common.DayOfWeekName(day), period, b.DisplayName()),
		Sidebar: buildSidebar(app, "batches"),
		Modal:   true,
		Main: fragments.TimetableSlotForm(fragments.TimetableFormView{
			Action:         routePath(app, nameTimetableSave, idStr),
			Cancel:         routePath(app, nameBatchDetail, idStr),
			ClearHref:      clearHref,
			Title:          fmt.Sprintf("%s • Period %d", common.DayOfWeekName(day), period),
			DayOfWeek:      strconv.Itoa(day),
			PeriodNo:       strconv.Itoa(period),
			StartTime:      cur.StartTime,
			EndTime:        cur.EndTime,
			RoomNumber:     cur.RoomNumber,
			CourseOptions:  courseOpts,
			TeacherOptions: teacherOpts,
		}),
	})
}

func batchCourseAdd(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	batchID, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	vals := common.RequestValues(r)
	courseID, _ := strconv.ParseInt(vals.Get("course_id"), 10, 64)
	periods, _ := strconv.Atoi(vals.Get("periods_per_week"))
	teacherID, _ := common.OptionalInt64(vals.Get("teacher_id"))
	if err := addBatchCourse(r.Context(), pool, batchID, courseID, teacherID, periods); err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	http.Redirect(w, r, routePath(app, nameBatchDetail, strconv.FormatInt(batchID, 10)), http.StatusSeeOther)
}

func batchCourseDelete(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	batchID, _ := common.ParseIDParam(r, "id")
	linkID, err := common.ParseIDParam(r, "link_id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	if err := removeBatchCourse(r.Context(), pool, linkID); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, routePath(app, nameBatchDetail, strconv.FormatInt(batchID, 10)), http.StatusSeeOther)
}

func batchTeacherAdd(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	batchID, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	vals := common.RequestValues(r)
	teacherID, _ := strconv.ParseInt(vals.Get("teacher_id"), 10, 64)
	if err := addBatchTeacher(r.Context(), pool, batchID, teacherID); err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	http.Redirect(w, r, routePath(app, nameBatchDetail, strconv.FormatInt(batchID, 10)), http.StatusSeeOther)
}

func batchTeacherDelete(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	batchID, _ := common.ParseIDParam(r, "id")
	teacherID, err := common.ParseIDParam(r, "teacher_id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	_ = removeBatchTeacher(r.Context(), pool, batchID, teacherID)
	http.Redirect(w, r, routePath(app, nameBatchDetail, strconv.FormatInt(batchID, 10)), http.StatusSeeOther)
}

func timetableSave(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	batchID, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	vals := common.RequestValues(r)
	day, _ := strconv.Atoi(vals.Get("day_of_week"))
	period, _ := strconv.Atoi(vals.Get("period_no"))
	courseID, _ := common.OptionalInt64(vals.Get("course_id"))
	teacherID, _ := common.OptionalInt64(vals.Get("teacher_id"))
	if err := upsertTimetableSlot(r.Context(), pool, batchID, day, period, courseID, teacherID, vals.Get("start_time"), vals.Get("end_time"), vals.Get("room_number")); err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	http.Redirect(w, r, routePath(app, nameBatchDetail, strconv.FormatInt(batchID, 10)), http.StatusSeeOther)
}

func timetableDelete(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	batchID, _ := common.ParseIDParam(r, "id")
	vals := common.RequestValues(r)
	day, _ := strconv.Atoi(vals.Get("day"))
	period, _ := strconv.Atoi(vals.Get("period"))
	_ = deleteTimetableSlot(r.Context(), pool, batchID, day, period)
	http.Redirect(w, r, routePath(app, nameBatchDetail, strconv.FormatInt(batchID, 10)), http.StatusSeeOther)
}

// ── Courses ───────────────────────────────────────────────────────────────────

func coursesList(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	vals := common.RequestValues(r)
	q := strings.TrimSpace(vals.Get("q"))
	dept := strings.TrimSpace(vals.Get("dept"))
	kind := strings.TrimSpace(vals.Get("kind"))
	sortSpec := strings.TrimSpace(vals.Get("sort"))
	courses, err := listCourses(r.Context(), pool, q, dept, kind, sortSpec)
	if err != nil {
		serverError(w, err)
		return
	}
	depts := listDepartments(r.Context(), pool)
	deptOpts := []fragments.SelectOption{{Value: "", Label: "All Departments", Selected: dept == ""}}
	for _, d := range depts {
		deptOpts = append(deptOpts, fragments.SelectOption{Value: d, Label: d, Selected: strings.EqualFold(d, dept)})
	}
	rows := make([]fragments.CourseRowView, 0, len(courses))
	for _, c := range courses {
		elective := "Core"
		if c.IsElective {
			elective = "Elective"
		}
		idStr := strconv.FormatInt(c.ID, 10)
		rows = append(rows, fragments.CourseRowView{
			ID:         idStr,
			Code:       c.Code,
			Name:       c.Name,
			Level:      c.Level,
			Subject:    c.Subject,
			Color:      common.SubjectColor(c.Code),
			Department: c.Department,
			Type:       elective,
			TypeStyle:  common.StatusBadgeStyle(elective),
			MaxMarks:   common.FormatMarksString(c.MaxMarks),
			IsActive:   c.IsActive,
			EditHref:   routePath(app, nameCourseEdit, idStr),
			DeleteHref: routePath(app, nameCourseDeleteConfirm, idStr),
		})
	}
	base := routePath(app, nameCoursesList)
	codeHref, codeDir := common.SortHref(base, vals, "code", sortSpec)
	nameHref, nameDir := common.SortHref(base, vals, "name", sortSpec)
	deptHref, deptDir := common.SortHref(base, vals, "department", sortSpec)
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "Courses",
		Sidebar: buildSidebar(app, "courses"),
		Crumbs:  []fragments.Crumb{{Label: "Academics", Href: routePath(app, nameDashboard)}, {Label: "Courses"}},
		Main: fragments.CoursesListPage(fragments.CoursesListView{
			Action:      base,
			Query:       q,
			Kind:        kind,
			Sort:        sortSpec,
			DeptOptions: deptOpts,
			Rows:        rows,
			Total:       strconv.Itoa(len(rows)),
			CanManage:   canManage(app, r),
			CreateHref:  routePath(app, nameCoursesNew),
			SortCode:    fragments.SortHeader{Label: "Code", Href: codeHref, Dir: codeDir},
			SortName:    fragments.SortHeader{Label: "Course", Href: nameHref, Dir: nameDir},
			SortDept:    fragments.SortHeader{Label: "Department", Href: deptHref, Dir: deptDir},
		}),
	})
}

func coursesNew(app *core.App, w http.ResponseWriter, r *http.Request) {
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "New Course",
		Sidebar: buildSidebar(app, "courses"),
		Modal:   true,
		Main: fragments.CourseForm(fragments.CourseFormView{
			Method:   http.MethodPost,
			Title:    "New Course",
			Action:   routePath(app, nameCoursesCreate),
			Cancel:   routePath(app, nameCoursesList),
			MaxMarks: "100",
			IsActive: true,
		}),
	})
}

func courseEdit(app *core.App, w http.ResponseWriter, r *http.Request) {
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
	c, err := getCourse(r.Context(), pool, id)
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	idStr := strconv.FormatInt(id, 10)
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "Edit " + c.Name,
		Sidebar: buildSidebar(app, "courses"),
		Modal:   true,
		Main: fragments.CourseForm(fragments.CourseFormView{
			Method:      http.MethodPut,
			Title:       "Edit " + c.Name,
			Action:      routePath(app, nameCourseUpdate, idStr),
			Cancel:      routePath(app, nameCoursesList),
			DeleteHref:  routePath(app, nameCourseDeleteConfirm, idStr),
			Code:        c.Code,
			Name:        c.Name,
			Level:       c.Level,
			Subject:     c.Subject,
			Department:  c.Department,
			Description: c.Description,
			MaxMarks:    common.FormatMarksString(c.MaxMarks),
			IsElective:  c.IsElective,
			IsActive:    c.IsActive,
		}),
	})
}

func coursesCreate(app *core.App, w http.ResponseWriter, r *http.Request) {
	saveCourseHandler(app, w, r, 0)
}

func courseUpdate(app *core.App, w http.ResponseWriter, r *http.Request) {
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	saveCourseHandler(app, w, r, id)
}

func saveCourseHandler(app *core.App, w http.ResponseWriter, r *http.Request, id int64) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	vals := common.RequestValues(r)
	maxMarks, _ := strconv.ParseFloat(vals.Get("max_marks"), 64)
	elective := vals.Get("is_elective") == "on" || vals.Get("is_elective") == "true" || vals.Get("is_elective") == "1"
	isActive := vals.Get("is_active") == "on" || vals.Get("is_active") == "true" || vals.Get("is_active") == "1"
	_, err = saveCourse(r.Context(), pool, id, vals.Get("code"), vals.Get("name"), vals.Get("level"), vals.Get("subject"), vals.Get("department"), vals.Get("description"), isActive, elective, maxMarks)
	if err != nil {
		method, action, title := http.MethodPost, routePath(app, nameCoursesCreate), "New Course"
		if id > 0 {
			idStr := strconv.FormatInt(id, 10)
			method, action, title = http.MethodPut, routePath(app, nameCourseUpdate, idStr), "Edit Course"
		}
		renderPage(app, w, r, statusFor(err), fragments.Page{
			Title:   title,
			Sidebar: buildSidebar(app, "courses"),
			Main: fragments.CourseForm(fragments.CourseFormView{
				Method:      method,
				Title:       title,
				Action:      action,
				Cancel:      routePath(app, nameCoursesList),
				Error:       err.Error(),
				Code:        vals.Get("code"),
				Name:        vals.Get("name"),
				Level:       vals.Get("level"),
				Subject:     vals.Get("subject"),
				Department:  vals.Get("department"),
				Description: vals.Get("description"),
				MaxMarks:    vals.Get("max_marks"),
				IsElective:  elective,
				IsActive:    isActive,
			}),
		})
		return
	}
	http.Redirect(w, r, routePath(app, nameCoursesList), http.StatusSeeOther)
}

func courseDeleteConfirm(app *core.App, w http.ResponseWriter, r *http.Request) {
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	idStr := strconv.FormatInt(id, 10)
	renderPage(app, w, r, http.StatusOK, fragments.Page{
		Title:   "Archive Course",
		Sidebar: buildSidebar(app, "courses"),
		Modal:   true,
		Main: fragments.DeleteConfirm(fragments.DeleteConfirmView{
			Title:   "Archive Course",
			Message: "This soft-deletes the course from active assignments while keeping existing exam marks intact.",
			Action:  routePath(app, nameCourseDelete, idStr),
			Cancel:  routePath(app, nameCoursesList),
		}),
	})
}

func courseDelete(app *core.App, w http.ResponseWriter, r *http.Request) {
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
	if err := softDeleteCourse(r.Context(), pool, id); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, routePath(app, nameCoursesList), http.StatusSeeOther)
}

func courseTeacherAdd(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	courseID, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	vals := common.RequestValues(r)
	teacherID, _ := strconv.ParseInt(vals.Get("teacher_id"), 10, 64)
	if err := addCourseTeacher(r.Context(), pool, courseID, teacherID); err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	http.Redirect(w, r, routePath(app, nameCoursesList), http.StatusSeeOther)
}

func courseTeacherDelete(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	courseID, _ := common.ParseIDParam(r, "id")
	teacherID, err := common.ParseIDParam(r, "teacher_id")
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}
	_ = removeCourseTeacher(r.Context(), pool, courseID, teacherID)
	http.Redirect(w, r, routePath(app, nameCoursesList), http.StatusSeeOther)
}
