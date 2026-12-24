package lib

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/lariv-in/lariv/core"
	httplib "github.com/lariv-in/lariv/plugins/http_server/lib"
	academicslib "github.com/lariv-in/lariv/plugins/school_academics/lib"
	attendancelib "github.com/lariv-in/lariv/plugins/school_attendance/lib"
	common "github.com/lariv-in/lariv/plugins/school_common/lib"
	defaultslib "github.com/lariv-in/lariv/plugins/school_defaults/lib"
	"github.com/lariv-in/lariv/plugins/school_exams/lib/fragments"
	studentslib "github.com/lariv-in/lariv/plugins/school_students/lib"
	usersLib "github.com/lariv-in/lariv/plugins/users/lib"
)

func renderPage(app *core.App, w http.ResponseWriter, r *http.Request, page fragments.Page) {
	renderPageStatus(app, w, r, http.StatusOK, page)
}

func renderPageStatus(app *core.App, w http.ResponseWriter, r *http.Request, status int, page fragments.Page) {
	name := fragments.FragDocument
	if httplib.IsNav(r) {
		name = fragments.FragNav
	} else if httplib.IsPartial(r) {
		name = fragments.FragBody
	}
	page.Modal = page.Modal && r.Method == http.MethodGet && httplib.IsPartial(r)
	req := r.WithContext(httplib.ContextWithApp(fragments.WithPage(r.Context(), page), app))
	if status == http.StatusOK {
		httplib.HTMLFragHandler(name).ServeHTTP(w, req)
		return
	}
	reg, err := httplib.FromApp(app)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	frag := reg[name]
	comp := frag.Render(app, req.Context())
	var buf bytes.Buffer
	if err := comp.Render(req.Context(), &buf); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}

func buildSidebar(app *core.App, active string) templ.Component {
	items := []fragments.MenuEntry{
		{Title: "All Exams", Href: routePath(app, nameDashboard), Active: active == "dashboard"},
	}
	return fragments.Sidebar(fragments.SidebarView{Sections: []fragments.SidebarSection{{Title: "Exams & Grades", Items: items}}})
}

func canManage(app *core.App, actor usersLib.Actor) bool {
	return actor.Superuser || usersLib.Allowed(app, AllowManage, actor.Role)
}

func examsDashboard(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	actor, _ := common.ActorFromBus(app, r.Context())
	vals := common.RequestValues(r)
	examType := strings.TrimSpace(vals.Get("exam_type"))
	statusFilter := strings.TrimSpace(vals.Get("status"))
	exams, err := listExams(r.Context(), pool, common.IsStudentOrParent(actor.Role), examType, statusFilter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	kpis := getExamKPIs(r.Context(), pool)
	avgGrade, _ := common.ComputeCBSEGrade(kpis.AvgPercent)
	rows := make([]fragments.ExamRowView, 0, len(exams))
	for _, e := range exams {
		status := "Draft"
		if e.IsPublished {
			status = "Published"
		}
		idStr := strconv.FormatInt(e.ID, 10)
		dateLabel := common.FormatDateIN(e.StartDate)
		if e.ExamAt != nil {
			dateLabel = e.ExamAt.Format("02 Jan 2006 15:04")
		}
		rows = append(rows, fragments.ExamRowView{
			ID:           idStr,
			Title:        e.Title,
			SemesterName: e.SemesterName,
			TypeLabel:    examTypeLabel(e.ExamType),
			MaxMarks:     formatMarks(e.MaxMarks),
			PassingMarks: formatMarks(e.PassingMarks),
			Status:       status,
			StatusStyle:  common.StatusBadgeStyle(status),
			RowStyle:     common.RowAccentStyle(status),
			Dates:        dateLabel,
			Href:         routePath(app, nameDetail, idStr),
		})
	}
	renderPage(app, w, r, fragments.Page{
		Title:   "Exams & Grades",
		Sidebar: buildSidebar(app, "dashboard"),
		Crumbs:  []fragments.Crumb{{Label: "Dashboard", Href: "/dashboard"}, {Label: "Exams & Grades"}},
		Main: fragments.DashboardPage(fragments.DashboardView{
			Action: routePath(app, nameDashboard),
			Type:   examType,
			Status: statusFilter,
			Stats: []fragments.StatCard{
				{Label: "Total Exams", Value: strconv.Itoa(kpis.TotalExams), Sub: fmt.Sprintf("%d published • %d draft", kpis.Published, kpis.Drafts), Accent: "#1e3a5f"},
				{Label: "Published", Value: strconv.Itoa(kpis.Published), Sub: "Visible to parents & students", Accent: "#16a34a"},
				{Label: "Marks Recorded", Value: strconv.Itoa(kpis.MarksEntered), Sub: "Course-student entries", Accent: "#4338ca"},
				{Label: "Overall Average", Value: common.FormatPercent(kpis.AvgPercent), Sub: "CBSE Grade " + avgGrade, Accent: common.ProgressColor(kpis.AvgPercent)},
			},
			Rows:       rows,
			CanManage:  canManage(app, actor),
			CreateHref: routePath(app, nameNew),
		}),
	})
}

func buildExamForm(app *core.App, r *http.Request, method, action, title, cancel, deleteHref, errMsg string, cur Exam) fragments.ExamFormView {
	pool, _ := common.PoolFromApp(app)
	var semesters []fragments.SelectOption
	if pool != nil {
		rows, err := pool.Query(r.Context(), `SELECT id, name, is_current FROM school_academics.semesters WHERE deleted_at IS NULL ORDER BY is_current DESC, start_at DESC`)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var id int64
				var name string
				var c bool
				if err := rows.Scan(&id, &name, &c); err == nil {
					sel := id == cur.SemesterID || (cur.SemesterID == 0 && c)
					semesters = append(semesters, fragments.SelectOption{Value: strconv.FormatInt(id, 10), Label: name, Selected: sel})
				}
			}
		}
	}
	maxS, passS := "100", "33"
	if cur.MaxMarks > 0 {
		maxS = formatMarks(cur.MaxMarks)
		passS = formatMarks(cur.PassingMarks)
	}
	et := cur.ExamType
	if et == "" {
		et = "mid_term"
	}
	durMin := ""
	if cur.DurationSeconds != nil && *cur.DurationSeconds > 0 {
		durMin = strconv.Itoa(*cur.DurationSeconds / 60)
	}
	examAt := ""
	if cur.ExamAt != nil {
		examAt = cur.ExamAt.Format("2006-01-02T15:04")
	}
	return fragments.ExamFormView{
		Method:          method,
		Title:           title,
		Action:          action,
		Cancel:          cancel,
		DeleteHref:      deleteHref,
		Error:           errMsg,
		ExamTitle:       cur.Title,
		DurationMinutes: durMin,
		ExamAt:          examAt,
		ExamType:        et,
		StartDate:       common.FormatDateISO(cur.StartDate),
		EndDate:         common.FormatDateISO(cur.EndDate),
		Semesters:       semesters,
		MaxMarks:        maxS,
		PassingMarks:    passS,
		Remarks:         cur.Remarks,
	}
}

func examsNew(app *core.App, w http.ResponseWriter, r *http.Request) {
	fv := buildExamForm(app, r, http.MethodPost, routePath(app, nameCreate), "New Examination", routePath(app, nameDashboard), "", "", Exam{})
	renderPage(app, w, r, fragments.Page{Title: "New Exam", Sidebar: buildSidebar(app, "dashboard"), Modal: true, Main: fragments.ExamForm(fv)})
}

func examEdit(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	exam, err := getExam(r.Context(), pool, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	idStr := strconv.FormatInt(id, 10)
	fv := buildExamForm(app, r, http.MethodPut, routePath(app, nameUpdate, idStr), "Edit "+exam.Title, routePath(app, nameDetail, idStr), routePath(app, nameDeleteConfirm, idStr), "", exam)
	renderPage(app, w, r, fragments.Page{Title: "Edit " + exam.Title, Sidebar: buildSidebar(app, "dashboard"), Modal: true, Main: fragments.ExamForm(fv)})
}

func examsCreate(app *core.App, w http.ResponseWriter, r *http.Request) {
	saveExamHandler(app, w, r, 0)
}

func examUpdate(app *core.App, w http.ResponseWriter, r *http.Request) {
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	saveExamHandler(app, w, r, id)
}

func saveExamHandler(app *core.App, w http.ResponseWriter, r *http.Request, id int64) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	v := common.RequestValues(r)
	semesterID, _ := strconv.ParseInt(v.Get("semester_id"), 10, 64)
	durMin, _ := strconv.Atoi(v.Get("duration_minutes"))
	maxM, _ := strconv.ParseFloat(v.Get("max_marks"), 64)
	passM, _ := strconv.ParseFloat(v.Get("passing_marks"), 64)
	exam, err := saveExam(r.Context(), pool, id, semesterID, v.Get("title"), v.Get("exam_type"), v.Get("start_date"), v.Get("end_date"), v.Get("exam_at"), durMin, maxM, passM, v.Get("remarks"))
	if err != nil {
		method, action, title, delHref := http.MethodPost, routePath(app, nameCreate), "New Examination", ""
		if id > 0 {
			idStr := strconv.FormatInt(id, 10)
			method, action, title = http.MethodPut, routePath(app, nameUpdate, idStr), "Edit Examination"
			delHref = routePath(app, nameDeleteConfirm, idStr)
		}
		fv := buildExamForm(app, r, method, action, title, routePath(app, nameDashboard), delHref, err.Error(), Exam{
			ID: id, SemesterID: semesterID, Title: v.Get("title"), ExamType: v.Get("exam_type"), MaxMarks: maxM, PassingMarks: passM, Remarks: v.Get("remarks"),
		})
		renderPageStatus(app, w, r, http.StatusUnprocessableEntity, fragments.Page{Title: title, Sidebar: buildSidebar(app, "dashboard"), Main: fragments.ExamForm(fv)})
		return
	}
	http.Redirect(w, r, routePath(app, nameDetail, strconv.FormatInt(exam.ID, 10)), http.StatusSeeOther)
}

func examDeleteConfirm(app *core.App, w http.ResponseWriter, r *http.Request) {
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	idStr := strconv.FormatInt(id, 10)
	renderPage(app, w, r, fragments.Page{
		Title:   "Archive Exam",
		Sidebar: buildSidebar(app, "dashboard"),
		Modal:   true,
		Main: fragments.DeleteConfirm(fragments.DeleteConfirmView{
			Title:   "Archive Examination",
			Message: "This removes the exam from active dashboards while preserving historical mark records.",
			Action:  routePath(app, nameDelete, idStr),
			Cancel:  routePath(app, nameDetail, idStr),
		}),
	})
}

func examDelete(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err := softDeleteExam(r.Context(), pool, id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, routePath(app, nameDashboard), http.StatusSeeOther)
}

func batchOpts(app *core.App, ctx context.Context, selected int64) []fragments.SelectOption {
	fn, ok := app.GetItem[academicslib.ListBatchesFunc]("school_academics", "services", "list_batches")
	if !ok || fn == nil {
		return nil
	}
	batches, err := fn(ctx)
	if err != nil {
		return nil
	}
	out := make([]fragments.SelectOption, 0, len(batches))
	for _, b := range batches {
		out = append(out, fragments.SelectOption{Value: strconv.FormatInt(b.ID, 10), Label: b.DisplayName, Selected: b.ID == selected})
	}
	return out
}

func examDetail(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	actor, _ := common.ActorFromBus(app, r.Context())
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	exam, err := getExam(r.Context(), pool, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	idStr := strconv.FormatInt(id, 10)
	batches := batchOpts(app, r.Context(), 0)
	compMap := batchMarksCompletion(r.Context(), pool, id)
	batchLinks := make([]fragments.BatchLinkView, 0, len(batches))
	for _, b := range batches {
		bid, _ := strconv.ParseInt(b.Value, 10, 64)
		comp := compMap[bid]
		pct := 0.0
		if comp.Expected > 0 {
			pct = float64(comp.Entered) * 100.0 / float64(comp.Expected)
			if pct > 100 {
				pct = 100
			}
		}
		batchLinks = append(batchLinks, fragments.BatchLinkView{
			Name:        b.Label,
			Completion:  fmt.Sprintf("%d / %d", comp.Entered, comp.Expected),
			PercentNum:  fmt.Sprintf("%.0f", pct),
			PercentText: fmt.Sprintf("%.0f%%", pct),
			BarColor:    common.ProgressColor(pct),
			MarksHref:   routePath(app, nameMarks, idStr) + "?batch_id=" + b.Value,
			ResultsHref: routePath(app, nameResults, idStr) + "?batch_id=" + b.Value,
			CSVHref:     routePath(app, nameResultsCSV, idStr) + "?batch_id=" + b.Value,
		})
	}
	status := "Draft"
	pubLabel := "Publish Results"
	pubVariant := "primary"
	if exam.IsPublished {
		status = "Published"
		pubLabel = "Unpublish"
		pubVariant = "outline"
	}
	durLabel := "—"
	if exam.DurationSeconds != nil && *exam.DurationSeconds > 0 {
		durLabel = fmt.Sprintf("%d min", *exam.DurationSeconds/60)
	}
	renderPage(app, w, r, fragments.Page{
		Title:   exam.Title,
		Sidebar: buildSidebar(app, "dashboard"),
		Crumbs:  []fragments.Crumb{{Label: "Exams & Grades", Href: routePath(app, nameDashboard)}, {Label: exam.Title}},
		Main: fragments.ExamDetailPage(fragments.ExamDetailView{
			Title:        exam.Title,
			SemesterName: exam.SemesterName,
			TypeLabel:    examTypeLabel(exam.ExamType),
			Duration:     durLabel,
			MaxMarks:     formatMarks(exam.MaxMarks),
			PassingMarks: formatMarks(exam.PassingMarks),
			Dates:        common.FormatDateIN(exam.StartDate) + " – " + common.FormatDateIN(exam.EndDate),
			Status:       status,
			StatusStyle:  common.StatusBadgeStyle(status),
			PublishLabel: pubLabel,
			PubVariant:   pubVariant,
			PublishHref:  routePath(app, namePublish, idStr),
			EditHref:     routePath(app, nameEdit, idStr),
			DeleteHref:   routePath(app, nameDeleteConfirm, idStr),
			Remarks:      exam.Remarks,
			CanManage:    canManage(app, actor),
			Batches:      batchLinks,
		}),
	})
}

func examPublish(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err := togglePublish(r.Context(), pool, id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, routePath(app, nameDetail, strconv.FormatInt(id, 10)), http.StatusSeeOther)
}

func examMarks(app *core.App, w http.ResponseWriter, r *http.Request) {
	renderMarksEntry(app, w, r, http.StatusOK, "")
}

func renderMarksEntry(app *core.App, w http.ResponseWriter, r *http.Request, status int, errMsg string) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	exam, err := getExam(r.Context(), pool, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	q := common.RequestValues(r)
	batchID, _ := strconv.ParseInt(q.Get("batch_id"), 10, 64)
	courseID, _ := strconv.ParseInt(q.Get("course_id"), 10, 64)
	batches := batchOpts(app, r.Context(), batchID)
	if batchID == 0 && len(batches) > 0 {
		batchID, _ = strconv.ParseInt(batches[0].Value, 10, 64)
		batches[0].Selected = true
	}
	idStr := strconv.FormatInt(id, 10)
	batchIDStr := strconv.FormatInt(batchID, 10)
	marksBase := routePath(app, nameMarks, idStr)

	var courses []fragments.SelectOption
	var tabs []fragments.CourseTabView
	if fn, ok := app.GetItem[academicslib.ListBatchCoursesFunc]("school_academics", "services", "list_batch_courses"); ok && fn != nil && batchID > 0 {
		list, _ := fn(r.Context(), batchID)
		for i, c := range list {
			sel := c.CourseID == courseID || (courseID == 0 && i == 0)
			if sel && courseID == 0 {
				courseID = c.CourseID
			}
			cidStr := strconv.FormatInt(c.CourseID, 10)
			courses = append(courses, fragments.SelectOption{Value: cidStr, Label: c.CourseCode + " — " + c.CourseName, Selected: sel})
			tabs = append(tabs, fragments.CourseTabView{
				Code:   c.CourseCode,
				Name:   c.CourseName,
				Active: sel,
				Href:   marksBase + "?batch_id=" + batchIDStr + "&course_id=" + cidStr,
			})
		}
	}
	var rows []fragments.MarkEntryRowView
	if batchID > 0 && courseID > 0 {
		grid, err := getMarksGrid(r.Context(), pool, id, batchID, courseID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		for _, m := range grid {
			val := ""
			grade := "—"
			if m.IsAbsent {
				grade = "AB"
			} else if m.Marks != nil {
				val = formatMarks(*m.Marks)
				if exam.MaxMarks > 0 {
					grade, _ = common.ComputeCBSEGrade(*m.Marks * 100.0 / exam.MaxMarks)
				}
			}
			rows = append(rows, fragments.MarkEntryRowView{
				StudentID:   strconv.FormatInt(m.StudentID, 10),
				RollNo:      m.RollNo,
				FullName:    m.FullName,
				Initials:    common.Initials(m.FullName),
				AvatarColor: common.AvatarColor(m.FullName),
				StudentNo:   m.StudentNo,
				Marks:       val,
				Grade:       grade,
				GradeStyle:  common.GradeBadgeStyle(grade),
				IsAbsent:    m.IsAbsent,
				Remarks:     m.Remarks,
			})
		}
	}
	renderPageStatus(app, w, r, status, fragments.Page{
		Title:   "Enter Marks — " + exam.Title,
		Sidebar: buildSidebar(app, "dashboard"),
		Crumbs:  []fragments.Crumb{{Label: "Exams", Href: routePath(app, nameDashboard)}, {Label: exam.Title, Href: routePath(app, nameDetail, idStr)}, {Label: "Marks Entry"}},
		Main: fragments.MarksEntryPage(fragments.MarksEntryView{
			SelectAction: marksBase,
			SaveAction:   routePath(app, nameMarksSave, idStr),
			ResultsHref:  routePath(app, nameResults, idStr) + "?batch_id=" + batchIDStr,
			ExamTitle:    exam.Title,
			MaxMarks:     formatMarks(exam.MaxMarks),
			PassingMarks: formatMarks(exam.PassingMarks),
			BatchID:      batchIDStr,
			CourseID:     strconv.FormatInt(courseID, 10),
			Saved:        r.URL.Query().Get("saved") == "1",
			Error:        errMsg,
			Batches:      batches,
			Courses:      courses,
			Tabs:         tabs,
			Rows:         rows,
		}),
	})
}

func examMarksSave(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	actor, _ := common.ActorFromBus(app, r.Context())
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	exam, err := getExam(r.Context(), pool, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	v := common.RequestValues(r)
	batchID, _ := strconv.ParseInt(v.Get("batch_id"), 10, 64)
	courseID, _ := strconv.ParseInt(v.Get("course_id"), 10, 64)
	seen := map[int64]bool{}
	var inputs []MarkInput
	for key := range v {
		if strings.HasPrefix(key, "marks_") {
			sid, err := strconv.ParseInt(strings.TrimPrefix(key, "marks_"), 10, 64)
			if err != nil || sid <= 0 || seen[sid] {
				continue
			}
			seen[sid] = true
			abRaw := v.Get("absent_" + strconv.FormatInt(sid, 10))
			absent := abRaw == "on" || abRaw == "1" || abRaw == "true"
			raw := strings.TrimSpace(v.Get(key))
			var m *float64
			if raw != "" {
				f, err := strconv.ParseFloat(raw, 64)
				if err != nil {
					renderMarksEntry(app, w, r, http.StatusUnprocessableEntity, "Marks must be a valid number.")
					return
				}
				m = &f
			}
			inputs = append(inputs, MarkInput{StudentID: sid, Marks: m, IsAbsent: absent, Remarks: v.Get("remarks_" + strconv.FormatInt(sid, 10))})
		}
	}
	if err := saveMarks(r.Context(), pool, exam, batchID, courseID, actor.UserID, inputs); err != nil {
		renderMarksEntry(app, w, r, http.StatusUnprocessableEntity, err.Error())
		return
	}
	http.Redirect(w, r, routePath(app, nameMarks, strconv.FormatInt(id, 10))+"?batch_id="+strconv.FormatInt(batchID, 10)+"&course_id="+strconv.FormatInt(courseID, 10)+"&saved=1", http.StatusSeeOther)
}

func examResults(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	exam, err := getExam(r.Context(), pool, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	batchID, _ := strconv.ParseInt(r.URL.Query().Get("batch_id"), 10, 64)
	batches := batchOpts(app, r.Context(), batchID)
	if batchID == 0 && len(batches) > 0 {
		batchID, _ = strconv.ParseInt(batches[0].Value, 10, 64)
		batches[0].Selected = true
	}
	courses, studs, err := getBatchResultsMatrix(r.Context(), pool, exam, batchID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	idStr := strconv.FormatInt(id, 10)
	var courseCols []string
	for _, c := range courses {
		courseCols = append(courseCols, c.Code)
	}
	var rows []fragments.ResultMatrixRowView
	for _, st := range studs {
		cells := make([]string, 0, len(courses))
		for _, c := range courses {
			v := st.Scores[c.ID]
			if v == "" {
				v = "—"
			}
			cells = append(cells, v)
		}
		res := "Pass"
		if !st.Passed {
			res = "Needs Review"
		}
		rows = append(rows, fragments.ResultMatrixRowView{
			RollNo:      st.RollNo,
			FullName:    st.FullName,
			IsTopper:    st.IsTopper,
			Cells:       cells,
			Total:       formatMarks(st.Total) + " / " + formatMarks(st.MaxTotal),
			Percent:     common.FormatPercent(st.Percent),
			Grade:       st.Grade,
			GradeStyle:  common.GradeBadgeStyle(st.Grade),
			Status:      res,
			StatusStyle: common.StatusBadgeStyle(res),
			ReportHref:  routePath(app, nameReportCard, idStr, strconv.FormatInt(st.StudentID, 10)),
		})
	}
	renderPage(app, w, r, fragments.Page{
		Title:   "Results — " + exam.Title,
		Sidebar: buildSidebar(app, "dashboard"),
		Crumbs:  []fragments.Crumb{{Label: "Exams", Href: routePath(app, nameDashboard)}, {Label: exam.Title, Href: routePath(app, nameDetail, idStr)}, {Label: "Results"}},
		Main: fragments.ResultsPage(fragments.ResultsView{
			ExamTitle:    exam.Title,
			SelectAction: routePath(app, nameResults, idStr),
			ExportHref:   routePath(app, nameResultsCSV, idStr) + "?batch_id=" + strconv.FormatInt(batchID, 10),
			Batches:      batches,
			CourseCols:   courseCols,
			Rows:         rows,
		}),
	})
}

func examResultsCSV(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	exam, err := getExam(r.Context(), pool, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	batchID, _ := strconv.ParseInt(r.URL.Query().Get("batch_id"), 10, 64)
	courses, studs, err := getBatchResultsMatrix(r.Context(), pool, exam, batchID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	headers := []string{"Roll No", "Student"}
	for _, c := range courses {
		headers = append(headers, c.Code)
	}
	headers = append(headers, "Total", "Max Total", "Percentage", "CBSE Grade", "Status")
	var csvRows [][]string
	for _, st := range studs {
		row := []string{st.RollNo, st.FullName}
		for _, c := range courses {
			row = append(row, st.Scores[c.ID])
		}
		res := "Pass"
		if !st.Passed {
			res = "Needs Review"
		}
		row = append(row, formatMarks(st.Total), formatMarks(st.MaxTotal), fmt.Sprintf("%.1f%%", st.Percent), st.Grade, res)
		csvRows = append(csvRows, row)
	}
	_ = common.CSVResponse(w, exam.Title+"_results", headers, csvRows)
}

func examReportCard(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	actor, _ := common.ActorFromBus(app, r.Context())
	id, err := common.ParseIDParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	studentID, err := common.ParseIDParam(r, "student_id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	exam, err := getExam(r.Context(), pool, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if common.IsStudentOrParent(actor.Role) && !exam.IsPublished {
		http.Error(w, "report card not published yet", http.StatusForbidden)
		return
	}
	getStudent, ok := app.GetItem[studentslib.GetStudentFunc]("school_students", "services", "get_student")
	if !ok || getStudent == nil {
		http.Error(w, "student service unavailable", http.StatusInternalServerError)
		return
	}
	st, found, err := getStudent(r.Context(), studentID, actor)
	if err != nil || !found {
		http.Error(w, "student not found", http.StatusNotFound)
		return
	}
	lines, obt, maxT, err := getReportCardLines(r.Context(), pool, exam, studentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	pct := 0.0
	if maxT > 0 {
		pct = obt * 100.0 / maxT
	}
	grade, remark := common.ComputeCBSEGrade(pct)
	rank, totalClass, batchAvg := getBatchRankAndAverage(r.Context(), pool, exam, st.BatchID, studentID)
	rankText := "—"
	if rank > 0 {
		rankText = fmt.Sprintf("#%d of %d", rank, totalClass)
	}
	attText := "—"
	if attFn, ok := app.GetItem[attendancelib.StudentSummaryFunc]("school_attendance", "services", "student_summary"); ok && attFn != nil {
		if sum, err := attFn(r.Context(), studentID); err == nil && sum.TotalDays > 0 {
			attText = common.FormatPercent(sum.Percent()) + " (" + strconv.Itoa(sum.Present+sum.Late) + "/" + strconv.Itoa(sum.TotalDays) + " days)"
		}
	}
	var lineViews []fragments.ReportLineView
	for _, l := range lines {
		m := "—"
		if l.IsAbsent {
			m = "AB"
		} else if l.MarksObtained != nil {
			m = formatMarks(*l.MarksObtained)
		}
		lineViews = append(lineViews, fragments.ReportLineView{
			Code:       l.CourseCode,
			Name:       l.CourseName,
			Max:        formatMarks(l.MaxMarks),
			Marks:      m,
			Grade:      l.Grade,
			GradeStyle: common.GradeBadgeStyle(l.Grade),
			Status:     l.Status,
			StatusSty:  common.StatusBadgeStyle(l.Status),
			Remarks:    l.Remark,
		})
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = fragments.ReportCardHTML(fragments.ReportCardView{
		SchoolName:   common.SchoolName,
		LogoDataURI:  defaultslib.LogoDataURI(),
		ExamTitle:    exam.Title,
		SemesterName: exam.SemesterName,
		StudentName:  st.FullName,
		StudentNo:    st.StudentNo,
		RollNo:       st.RollNo,
		BatchName:    st.BatchName,
		Attendance:   attText,
		RankText:     rankText,
		BatchAvg:     common.FormatPercent(batchAvg),
		Total:        formatMarks(obt) + " / " + formatMarks(maxT),
		Percent:      common.FormatPercent(pct),
		OverallGrade: grade,
		GradeStyle:   common.GradeBadgeStyle(grade),
		OverallNote:  remark,
		Lines:        lineViews,
	}).Render(r.Context(), w)
}
