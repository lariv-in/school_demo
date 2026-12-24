package lib

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/a-h/templ"
	"github.com/lariv-in/lariv/core"
	dashboard "github.com/lariv-in/lariv/plugins/dashboard/lib"
	httplib "github.com/lariv-in/lariv/plugins/http_server/lib"
	academicslib "github.com/lariv-in/lariv/plugins/school_academics/lib"
	"github.com/lariv-in/lariv/plugins/school_attendance/lib/fragments"
	common "github.com/lariv-in/lariv/plugins/school_common/lib"
	studentslib "github.com/lariv-in/lariv/plugins/school_students/lib"
	usersLib "github.com/lariv-in/lariv/plugins/users/lib"
)

func Install(app *core.App) error {
	if err := installMigration(app); err != nil {
		return err
	}
	if err := usersLib.SetAllowlist(app, AllowView, nil); err != nil {
		return err
	}
	if err := usersLib.SetAllowlist(app, AllowMark, nil); err != nil {
		return err
	}
	if err := installRoutes(app); err != nil {
		return err
	}
	if err := installFragments(app); err != nil {
		return err
	}
	app.SetItem(studentSummaryService(app), busNamespace, "services", "student_summary")
	academicslib.RegisterSidebarItem(app, academicslib.SidebarItem{
		Key:       "attendance",
		Order:     30,
		Title:     "Attendance",
		ActiveKey: "attendance",
		Href:      func(a *core.App) string { return routePath(a, nameDashboard) },
	})
	studentslib.RegisterRelatedSection(app, studentslib.RelatedSection{
		Key:   "attendance",
		Order: 20,
		Load: func(ctx context.Context, _ *http.Request, studentID int64, _ usersLib.Actor) templ.Component {
			pool, err := common.PoolFromApp(app)
			if err != nil {
				return nil
			}
			sum, recents, err := getStudentAttendanceSummary(ctx, pool, studentID)
			if err != nil {
				return nil
			}
			pct := sum.Percent()
			return fragments.StudentAttendancePanel(fragments.StudentSummaryView{
				TotalDays:  sum.TotalDays,
				Present:    sum.Present,
				Absent:     sum.Absent,
				Late:       sum.Late,
				Excused:    sum.Excused,
				Percent:    common.FormatPercent(pct),
				PercentNum: fmt.Sprintf("%.1f", pct),
				BarColor:   common.ProgressColor(pct),
				IsLow:      sum.TotalDays >= 3 && pct < 75.0,
				Recents:    recents,
			})
		},
	})
	key, err := httplib.Key(app, routeOwner, nameDashboard)
	if err != nil {
		return err
	}
	app.SetItem(dashboard.AppTile{
		Key:         DashboardAppKey,
		VerboseName: "Attendance",
		Route:       key,
		Icon:        "checklist",
		Type:        dashboard.PluginTypeApp,
	}, "dashboard", "apps", DashboardAppKey)
	return nil
}

// StudentSummaryService is exported on bus for school_exams report cards.
type StudentSummaryData struct {
	TotalDays int
	Present   int
	Absent    int
	Late      int
	Excused   int
}

func (s StudentSummaryData) Percent() float64 {
	if s.TotalDays <= 0 {
		return 0
	}
	return float64(s.Present+s.Late) * 100.0 / float64(s.TotalDays)
}

type StudentSummaryFunc = func(ctx context.Context, studentID int64) (StudentSummaryData, error)

func studentSummaryService(app *core.App) StudentSummaryFunc {
	return func(ctx context.Context, studentID int64) (StudentSummaryData, error) {
		pool, err := common.PoolFromApp(app)
		if err != nil {
			return StudentSummaryData{}, err
		}
		sum, _, err := getStudentAttendanceSummary(ctx, pool, studentID)
		return sum, err
	}
}

func todayISO() string { return time.Now().Format("2006-01-02") }
