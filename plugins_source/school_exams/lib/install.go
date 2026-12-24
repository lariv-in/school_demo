package lib

import (
	"context"
	"net/http"
	"strconv"

	"github.com/a-h/templ"
	"github.com/lariv-in/lariv/core"
	dashboard "github.com/lariv-in/lariv/plugins/dashboard/lib"
	httplib "github.com/lariv-in/lariv/plugins/http_server/lib"
	academicslib "github.com/lariv-in/lariv/plugins/school_academics/lib"
	common "github.com/lariv-in/lariv/plugins/school_common/lib"
	"github.com/lariv-in/lariv/plugins/school_exams/lib/fragments"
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
	if err := usersLib.SetAllowlist(app, AllowManage, nil); err != nil {
		return err
	}
	if err := installRoutes(app); err != nil {
		return err
	}
	if err := installFragments(app); err != nil {
		return err
	}
	academicslib.RegisterSidebarItem(app, academicslib.SidebarItem{
		Key:       "exams",
		Order:     40,
		Title:     "Exams & Grades",
		ActiveKey: "exams",
		Href:      func(a *core.App) string { return routePath(a, nameDashboard) },
	})
	studentslib.RegisterRelatedSection(app, studentslib.RelatedSection{
		Key:   "exams",
		Order: 30,
		Load: func(ctx context.Context, _ *http.Request, studentID int64, actor usersLib.Actor) templ.Component {
			pool, err := common.PoolFromApp(app)
			if err != nil {
				return nil
			}
			publishedOnly := common.IsStudentOrParent(actor.Role)
			summaries, err := listStudentExamSummaries(ctx, pool, studentID, publishedOnly)
			if err != nil || len(summaries) == 0 {
				return nil
			}
			rows := make([]fragments.StudentExamRowView, 0, len(summaries))
			for _, s := range summaries {
				rows = append(rows, fragments.StudentExamRowView{
					ExamTitle:  s.ExamTitle,
					Courses:    strconv.Itoa(s.CourseCount),
					Total:      formatMarks(s.TotalObtained) + " / " + formatMarks(s.TotalMax),
					Percent:    common.FormatPercent(s.Percent),
					Grade:      s.Grade,
					GradeStyle: common.GradeBadgeStyle(s.Grade),
					ReportHref: routePath(app, nameReportCard, strconv.FormatInt(s.ExamID, 10), strconv.FormatInt(studentID, 10)),
				})
			}
			return fragments.StudentExamsPanel(rows)
		},
	})
	key, err := httplib.Key(app, routeOwner, nameDashboard)
	if err != nil {
		return err
	}
	app.SetItem(dashboard.AppTile{
		Key:         DashboardAppKey,
		VerboseName: "Exams & Grades",
		Route:       key,
		Icon:        "certificate",
		Type:        dashboard.PluginTypeApp,
	}, "dashboard", "apps", DashboardAppKey)
	return nil
}
