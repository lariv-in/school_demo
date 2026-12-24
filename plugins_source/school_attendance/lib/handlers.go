package lib

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lariv-in/lariv/core"
	httplib "github.com/lariv-in/lariv/plugins/http_server/lib"
	academicslib "github.com/lariv-in/lariv/plugins/school_academics/lib"
	"github.com/lariv-in/lariv/plugins/school_attendance/lib/fragments"
	common "github.com/lariv-in/lariv/plugins/school_common/lib"
	usersLib "github.com/lariv-in/lariv/plugins/users/lib"
)

func renderPage(app *core.App, w http.ResponseWriter, r *http.Request, page fragments.Page) {
	name := fragments.FragDocument
	if httplib.IsNav(r) {
		name = fragments.FragNav
	} else if httplib.IsPartial(r) {
		name = fragments.FragBody
	}
	req := r.WithContext(httplib.ContextWithApp(fragments.WithPage(r.Context(), page), app))
	httplib.HTMLFragHandler(name).ServeHTTP(w, req)
}

func buildSidebar(app *core.App, active string, canMark bool) templ.Component {
	items := []fragments.MenuEntry{{Title: "Dashboard", Href: routePath(app, nameDashboard), Active: active == "dashboard"}}
	if canMark {
		items = append(items, fragments.MenuEntry{Title: "Mark Register", Href: routePath(app, nameRegister), Active: active == "register"})
	}
	items = append(items, fragments.MenuEntry{Title: "History", Href: routePath(app, nameHistory), Active: active == "history"})
	return fragments.Sidebar(fragments.SidebarView{Sections: []fragments.SidebarSection{{Title: "Attendance", Items: items}}})
}

func canMark(app *core.App, actor usersLib.Actor) bool {
	return actor.Superuser || usersLib.Allowed(app, AllowMark, actor.Role)
}

func batchOpts(app *core.App, ctx context.Context, selected int64, includeAll bool) []fragments.SelectOption {
	fn, ok := app.GetItem[academicslib.ListBatchesFunc]("school_academics", "services", "list_batches")
	if !ok || fn == nil {
		return nil
	}
	batches, err := fn(ctx)
	if err != nil {
		return nil
	}
	out := make([]fragments.SelectOption, 0, len(batches)+1)
	if includeAll {
		out = append(out, fragments.SelectOption{Value: "", Label: "All Batches", Selected: selected == 0})
	}
	for _, b := range batches {
		out = append(out, fragments.SelectOption{Value: strconv.FormatInt(b.ID, 10), Label: b.DisplayName, Selected: b.ID == selected})
	}
	return out
}

type ownStudent struct {
	ID   int64
	Name string
}

func findOwnStudents(ctx context.Context, pool *pgxpool.Pool, actor usersLib.Actor) []ownStudent {
	var q string
	if actor.Role == common.RoleStudent {
		q = `SELECT id, full_name FROM school_students.students WHERE user_id = $1 AND deleted_at IS NULL ORDER BY id ASC`
	} else if actor.Role == common.RoleParent {
		q = `SELECT id, full_name FROM school_students.students WHERE parent_user_id = $1 AND deleted_at IS NULL ORDER BY id ASC`
	} else {
		return nil
	}
	rows, err := pool.Query(ctx, q, actor.UserID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []ownStudent
	for rows.Next() {
		var s ownStudent
		if err := rows.Scan(&s.ID, &s.Name); err == nil {
			out = append(out, s)
		}
	}
	return out
}

func attendanceDashboard(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	actor, _ := common.ActorFromBus(app, r.Context())
	cm := canMark(app, actor)

	if common.IsStudentOrParent(actor.Role) {
		kids := findOwnStudents(r.Context(), pool, actor)
		panels := make([]fragments.StudentSummaryView, 0, len(kids))
		for _, k := range kids {
			if sum, recents, err := getStudentAttendanceSummary(r.Context(), pool, k.ID); err == nil {
				pct := sum.Percent()
				panels = append(panels, fragments.StudentSummaryView{
					StudentName: k.Name,
					TotalDays:   sum.TotalDays,
					Present:     sum.Present,
					Absent:      sum.Absent,
					Late:        sum.Late,
					Excused:     sum.Excused,
					Percent:     common.FormatPercent(pct),
					PercentNum:  fmt.Sprintf("%.1f", pct),
					BarColor:    common.ProgressColor(pct),
					IsLow:       sum.TotalDays >= 3 && pct < 75.0,
					Recents:     recents,
				})
			}
		}
		renderPage(app, w, r, fragments.Page{
			Title:   "Attendance",
			Sidebar: buildSidebar(app, "dashboard", false),
			Crumbs:  []fragments.Crumb{{Label: "Dashboard", Href: "/dashboard"}, {Label: "Attendance"}},
			Main: fragments.DashboardPage(fragments.DashboardView{
				IsPortal:      true,
				StudentPanels: panels,
			}),
		})
		return
	}

	today := todayISO()
	sessions, rate := overallRate(r.Context(), pool)
	checklist, _ := todayBatchChecklist(r.Context(), pool, today)
	markedCount := 0
	clViews := make([]fragments.ChecklistCardView, 0, len(checklist))
	for _, c := range checklist {
		if c.Marked {
			markedCount++
		}
		status := "Pending"
		btnLabel := "Mark Now"
		if c.Marked {
			status = "Marked"
			btnLabel = "Review"
		}
		clViews = append(clViews, fragments.ChecklistCardView{
			BatchName:   c.BatchName,
			Marked:      c.Marked,
			Status:      status,
			StatusStyle: common.StatusBadgeStyle(status),
			Summary:     fmt.Sprintf("%d present • %d absent", c.Present, c.Absent),
			Rate:        common.FormatPercent(c.Rate),
			TakenBy:     c.TakenBy,
			BtnLabel:    btnLabel,
			Href:        routePath(app, nameRegister) + "?batch_id=" + strconv.FormatInt(c.BatchID, 10) + "&date=" + today,
		})
	}
	trendRaw, _ := attendanceTrend(r.Context(), pool, 14)
	trend := make([]fragments.TrendBarView, 0, len(trendRaw))
	for _, tp := range trendRaw {
		trend = append(trend, fragments.TrendBarView{
			Label:   tp.Label,
			Percent: fmt.Sprintf("%.0f%%", tp.Percent),
			Height:  fmt.Sprintf("%.1f", tp.Percent),
			Color:   common.ProgressColor(tp.Percent),
		})
	}
	lowRows, _ := lowAttendanceStudents(r.Context(), pool)
	lowViews := make([]fragments.LowRowView, 0, len(lowRows))
	for _, lr := range lowRows {
		waMsg := fmt.Sprintf("Hello %s, %s's attendance is currently %s (%d/%d days) at %s. Please contact the class teacher.",
			lr.GuardianName, lr.FullName, common.FormatPercent(lr.Percent), lr.PresentDays, lr.TotalDays, common.SchoolName)
		lowViews = append(lowViews, fragments.LowRowView{
			StudentName: lr.FullName,
			BatchName:   lr.BatchName,
			Present:     strconv.Itoa(lr.PresentDays),
			Total:       strconv.Itoa(lr.TotalDays),
			Percent:     common.FormatPercent(lr.Percent),
			PercentNum:  fmt.Sprintf("%.1f", lr.Percent),
			WhatsAppURL: common.WhatsAppURL(lr.GuardianPhone, waMsg),
			Href:        "/dashboard/school/students/" + strconv.FormatInt(lr.StudentID, 10),
		})
	}
	renderPage(app, w, r, fragments.Page{
		Title:   "Attendance",
		Sidebar: buildSidebar(app, "dashboard", cm),
		Crumbs:  []fragments.Crumb{{Label: "Dashboard", Href: "/dashboard"}, {Label: "Attendance"}},
		Main: fragments.DashboardPage(fragments.DashboardView{
			TodayLabel: today,
			Stats: []fragments.StatCard{
				{Label: "Overall Attendance", Value: common.FormatPercent(rate), Sub: "Across all recorded days", Accent: common.ProgressColor(rate)},
				{Label: "Today Marked", Value: fmt.Sprintf("%d / %d", markedCount, len(checklist)), Sub: "Active batches for " + today, Accent: "#1e3a5f"},
				{Label: "Sessions Recorded", Value: strconv.Itoa(sessions), Sub: "Total daily registers", Accent: "#4338ca"},
				{Label: "Low Attendance (<75%)", Value: strconv.Itoa(len(lowViews)), Sub: "Students needing follow-up", Accent: "#dc2626"},
			},
			Checklist:    clViews,
			Trend:        trend,
			LowRows:      lowViews,
			CanMark:      cm,
			RegisterHref: routePath(app, nameRegister),
			HistoryHref:  routePath(app, nameHistory),
			ExportHref:   routePath(app, nameExportCSV),
		}),
	})
}

func attendanceRegister(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	actor, _ := common.ActorFromBus(app, r.Context())
	q := r.URL.Query()
	batchID, _ := strconv.ParseInt(q.Get("batch_id"), 10, 64)
	dateStr := strings.TrimSpace(q.Get("date"))
	if dateStr == "" {
		dateStr = todayISO()
	}
	parsedDate, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		parsedDate = time.Now()
		dateStr = parsedDate.Format("2006-01-02")
	}
	opts := batchOpts(app, r.Context(), batchID, false)
	if batchID == 0 && len(opts) > 0 {
		batchID, _ = strconv.ParseInt(opts[0].Value, 10, 64)
		opts[0].Selected = true
	}
	batchName := ""
	for _, o := range opts {
		if o.Selected {
			batchName = o.Label
		}
	}
	var rows []fragments.RegisterRowView
	var remarks string
	presentC, absentC, lateC, excusedC := 0, 0, 0, 0
	if batchID > 0 {
		reg, err := getRegister(r.Context(), pool, batchID, dateStr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		remarks = getRegisterRemarks(r.Context(), pool, batchID, dateStr)
		for _, item := range reg {
			switch item.Status {
			case "absent":
				absentC++
			case "late":
				lateC++
			case "excused":
				excusedC++
			default:
				presentC++
			}
			rows = append(rows, fragments.RegisterRowView{
				StudentID:   strconv.FormatInt(item.StudentID, 10),
				StudentNo:   item.StudentNo,
				RollNo:      item.RollNo,
				FullName:    item.FullName,
				Initials:    common.Initials(item.FullName),
				AvatarColor: common.AvatarColor(item.FullName),
				Status:      item.Status,
				Note:        item.Note,
			})
		}
	}
	base := routePath(app, nameRegister)
	batchIDStr := strconv.FormatInt(batchID, 10)
	prevDate := parsedDate.AddDate(0, 0, -1).Format("2006-01-02")
	nextDate := parsedDate.AddDate(0, 0, 1).Format("2006-01-02")
	saved := q.Get("saved") == "1"
	renderPage(app, w, r, fragments.Page{
		Title:   "Mark Attendance",
		Sidebar: buildSidebar(app, "register", canMark(app, actor)),
		Crumbs:  []fragments.Crumb{{Label: "Attendance", Href: routePath(app, nameDashboard)}, {Label: "Mark Register"}},
		Main: fragments.RegisterPage(fragments.RegisterView{
			SelectAction: base,
			SaveAction:   routePath(app, nameRegisterSave),
			BatchID:      batchIDStr,
			BatchName:    batchName,
			Date:         dateStr,
			DatePretty:   parsedDate.Format("Mon, 02 Jan 2006"),
			PrevHref:     base + "?batch_id=" + batchIDStr + "&date=" + prevDate,
			TodayHref:    base + "?batch_id=" + batchIDStr + "&date=" + todayISO(),
			NextHref:     base + "?batch_id=" + batchIDStr + "&date=" + nextDate,
			Saved:        saved,
			PresentCount: strconv.Itoa(presentC),
			AbsentCount:  strconv.Itoa(absentC),
			LateCount:    strconv.Itoa(lateC),
			ExcusedCount: strconv.Itoa(excusedC),
			Remarks:      remarks,
			Batches:      opts,
			Rows:         rows,
		}),
	})
}

func attendanceRegisterSave(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	actor, _ := common.ActorFromBus(app, r.Context())
	vals := common.RequestValues(r)
	batchID, _ := strconv.ParseInt(vals.Get("batch_id"), 10, 64)
	dateStr := strings.TrimSpace(vals.Get("date"))
	marks := map[int64]string{}
	notes := map[int64]string{}
	for key, vs := range vals {
		if strings.HasPrefix(key, "status_") && len(vs) > 0 {
			if sid, err := strconv.ParseInt(strings.TrimPrefix(key, "status_"), 10, 64); err == nil && sid > 0 {
				marks[sid] = vs[0]
			}
		} else if strings.HasPrefix(key, "note_") && len(vs) > 0 {
			if sid, err := strconv.ParseInt(strings.TrimPrefix(key, "note_"), 10, 64); err == nil && sid > 0 {
				notes[sid] = vs[0]
			}
		}
	}
	if err := saveRegister(r.Context(), pool, batchID, dateStr, actor.UserID, vals.Get("remarks"), marks, notes); err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	http.Redirect(w, r, routePath(app, nameRegister)+"?batch_id="+strconv.FormatInt(batchID, 10)+"&date="+dateStr+"&saved=1", http.StatusSeeOther)
}

func attendanceHistory(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	actor, _ := common.ActorFromBus(app, r.Context())
	vals := common.RequestValues(r)
	batchID, _ := strconv.ParseInt(vals.Get("batch_id"), 10, 64)
	from := strings.TrimSpace(vals.Get("from"))
	to := strings.TrimSpace(vals.Get("to"))
	hist, err := listHistory(r.Context(), pool, batchID, from, to)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	rows := make([]fragments.HistoryRowView, 0, len(hist))
	for _, h := range hist {
		pct := 0.0
		if h.Total > 0 {
			pct = float64(h.Present+h.Late) * 100.0 / float64(h.Total)
		}
		rows = append(rows, fragments.HistoryRowView{
			Date:      h.Date,
			BatchName: h.BatchName,
			TakenBy:   h.TakenBy,
			Present:   strconv.Itoa(h.Present + h.Late),
			Absent:    strconv.Itoa(h.Absent),
			Total:     strconv.Itoa(h.Total),
			Rate:      common.FormatPercent(pct),
			RateColor: common.ProgressColor(pct),
			Href:      routePath(app, nameRegister) + "?batch_id=" + strconv.FormatInt(h.BatchID, 10) + "&date=" + h.Date,
		})
	}
	exportURL := routePath(app, nameExportCSV)
	if enc := vals.Encode(); enc != "" {
		exportURL += "?" + enc
	}
	renderPage(app, w, r, fragments.Page{
		Title:   "Attendance History",
		Sidebar: buildSidebar(app, "history", canMark(app, actor)),
		Crumbs:  []fragments.Crumb{{Label: "Attendance", Href: routePath(app, nameDashboard)}, {Label: "History"}},
		Main: fragments.HistoryPage(fragments.HistoryView{
			Action:     routePath(app, nameHistory),
			ExportHref: exportURL,
			FromDate:   from,
			ToDate:     to,
			Batches:    batchOpts(app, r.Context(), batchID, true),
			Rows:       rows,
		}),
	})
}

func attendanceExportCSV(app *core.App, w http.ResponseWriter, r *http.Request) {
	pool, err := common.PoolFromApp(app)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	vals := common.RequestValues(r)
	batchID, _ := strconv.ParseInt(vals.Get("batch_id"), 10, 64)
	hist, err := listHistory(r.Context(), pool, batchID, strings.TrimSpace(vals.Get("from")), strings.TrimSpace(vals.Get("to")))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	csvRows := make([][]string, 0, len(hist))
	for _, h := range hist {
		pct := 0.0
		if h.Total > 0 {
			pct = float64(h.Present+h.Late) * 100.0 / float64(h.Total)
		}
		csvRows = append(csvRows, []string{
			h.Date, h.BatchName, h.TakenBy,
			strconv.Itoa(h.Present), strconv.Itoa(h.Late), strconv.Itoa(h.Absent), strconv.Itoa(h.Total),
			fmt.Sprintf("%.1f%%", pct),
		})
	}
	_ = common.CSVResponse(w, "aravalli_attendance_history",
		[]string{"Date", "Batch", "Recorded By", "Present", "Late", "Absent", "Total", "Attendance Rate"},
		csvRows)
}
