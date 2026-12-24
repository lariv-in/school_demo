package lib

import (
	"fmt"
	"net/http"

	"github.com/lariv-in/lariv/core"
	httplib "github.com/lariv-in/lariv/plugins/http_server/lib"
	common "github.com/lariv-in/lariv/plugins/school_common/lib"
	usersLib "github.com/lariv-in/lariv/plugins/users/lib"
)

const routeOwner = "school_academics"

const (
	nameDashboard            = "dashboard"
	nameProgramsList         = "programs_list"
	nameProgramsNew          = "programs_new"
	nameProgramsCreate       = "programs_create"
	nameProgramEdit          = "program_edit"
	nameProgramUpdate        = "program_update"
	nameProgramDeleteConfirm = "program_delete_confirm"
	nameProgramDelete        = "program_delete"
	nameSemestersList        = "semesters_list"
	nameSemestersNew         = "semesters_new"
	nameSemestersCreate      = "semesters_create"
	nameSemesterEdit         = "semester_edit"
	nameSemesterUpdate       = "semester_update"
	nameSemesterDeleteConf   = "semester_delete_confirm"
	nameSemesterDelete       = "semester_delete"
	nameSemesterSetCurrent   = "semester_set_current"
	nameBatchesList          = "batches_list"
	nameBatchesListQuery     = "batches_list_query"
	nameBatchesNew           = "batches_new"
	nameBatchesCreate        = "batches_create"
	nameBatchDetail          = "batch_detail"
	nameBatchEdit            = "batch_edit"
	nameBatchUpdate          = "batch_update"
	nameBatchDeleteConfirm   = "batch_delete_confirm"
	nameBatchDelete          = "batch_delete"
	nameBatchCourseAdd       = "batch_course_add"
	nameBatchCourseDelete    = "batch_course_delete"
	nameBatchTeacherAdd      = "batch_teacher_add"
	nameBatchTeacherDelete   = "batch_teacher_delete"
	nameTimetableEdit        = "timetable_edit"
	nameTimetableSave        = "timetable_save"
	nameTimetableDelete      = "timetable_delete"
	nameCoursesList          = "courses_list"
	nameCoursesListQuery     = "courses_list_query"
	nameCoursesNew           = "courses_new"
	nameCoursesCreate        = "courses_create"
	nameCourseEdit           = "course_edit"
	nameCourseUpdate         = "course_update"
	nameCourseDeleteConfirm  = "course_delete_confirm"
	nameCourseDelete         = "course_delete"
	nameCourseTeacherAdd     = "course_teacher_add"
	nameCourseTeacherDelete  = "course_teacher_delete"
	nameTeachersList         = "teachers_list"
	nameTeachersListQuery    = "teachers_list_query"
	nameTeachersNew          = "teachers_new"
	nameTeachersCreate       = "teachers_create"
	nameTeacherDetail        = "teacher_detail"
	nameTeacherEdit          = "teacher_edit"
	nameTeacherUpdate        = "teacher_update"
	nameTeacherDeleteConfirm = "teacher_delete_confirm"
	nameTeacherDelete        = "teacher_delete"
)

type handlerFunc func(app *core.App, w http.ResponseWriter, r *http.Request)

type routeSpec struct {
	name   string
	method string
	path   string
	allow  string
	handle handlerFunc
}

func routeSpecs() []routeSpec {
	get, post, put, del, qry := httplib.MethodGet, httplib.MethodPost, httplib.MethodPut, httplib.MethodDelete, httplib.MethodQuery
	const p = "/dashboard/school/academics"
	return []routeSpec{
		{nameDashboard, get, p, AllowView, academicsDashboard},
		{nameProgramsList, get, p + "/programs", AllowView, programsList},
		{nameProgramsNew, get, p + "/programs/new", AllowManage, programsNew},
		{nameProgramsCreate, post, p + "/programs", AllowManage, programsCreate},
		{nameProgramEdit, get, p + "/programs/{id}/edit", AllowManage, programEdit},
		{nameProgramUpdate, put, p + "/programs/{id}", AllowManage, programUpdate},
		{nameProgramDeleteConfirm, get, p + "/programs/{id}/delete", AllowManage, programDeleteConfirm},
		{nameProgramDelete, del, p + "/programs/{id}", AllowManage, programDelete},
		{nameSemestersList, get, p + "/semesters", AllowView, semestersList},
		{nameSemestersNew, get, p + "/semesters/new", AllowManage, semestersNew},
		{nameSemestersCreate, post, p + "/semesters", AllowManage, semestersCreate},
		{nameSemesterEdit, get, p + "/semesters/{id}/edit", AllowManage, semesterEdit},
		{nameSemesterUpdate, put, p + "/semesters/{id}", AllowManage, semesterUpdate},
		{nameSemesterDeleteConf, get, p + "/semesters/{id}/delete", AllowManage, semesterDeleteConfirm},
		{nameSemesterDelete, del, p + "/semesters/{id}", AllowManage, semesterDelete},
		{nameSemesterSetCurrent, post, p + "/semesters/{id}/current", AllowManage, semesterSetCurrent},
		{nameBatchesList, get, p + "/batches", AllowView, batchesList},
		{nameBatchesListQuery, qry, p + "/batches", AllowView, batchesList},
		{nameBatchesNew, get, p + "/batches/new", AllowManage, batchesNew},
		{nameBatchesCreate, post, p + "/batches", AllowManage, batchesCreate},
		{nameBatchDetail, get, p + "/batches/{id}", AllowView, batchDetail},
		{nameBatchEdit, get, p + "/batches/{id}/edit", AllowManage, batchEdit},
		{nameBatchUpdate, put, p + "/batches/{id}", AllowManage, batchUpdate},
		{nameBatchDeleteConfirm, get, p + "/batches/{id}/delete", AllowManage, batchDeleteConfirm},
		{nameBatchDelete, del, p + "/batches/{id}", AllowManage, batchDelete},
		{nameBatchCourseAdd, post, p + "/batches/{id}/courses", AllowManage, batchCourseAdd},
		{nameBatchCourseDelete, post, p + "/batches/{id}/courses/{link_id}/delete", AllowManage, batchCourseDelete},
		{nameBatchTeacherAdd, post, p + "/batches/{id}/teachers", AllowManage, batchTeacherAdd},
		{nameBatchTeacherDelete, post, p + "/batches/{id}/teachers/{teacher_id}/delete", AllowManage, batchTeacherDelete},
		{nameTimetableEdit, get, p + "/batches/{id}/timetable/edit", AllowManage, timetableEdit},
		{nameTimetableSave, post, p + "/batches/{id}/timetable", AllowManage, timetableSave},
		{nameTimetableDelete, post, p + "/batches/{id}/timetable/delete", AllowManage, timetableDelete},
		{nameCoursesList, get, p + "/courses", AllowView, coursesList},
		{nameCoursesListQuery, qry, p + "/courses", AllowView, coursesList},
		{nameCoursesNew, get, p + "/courses/new", AllowManage, coursesNew},
		{nameCoursesCreate, post, p + "/courses", AllowManage, coursesCreate},
		{nameCourseEdit, get, p + "/courses/{id}/edit", AllowManage, courseEdit},
		{nameCourseUpdate, put, p + "/courses/{id}", AllowManage, courseUpdate},
		{nameCourseDeleteConfirm, get, p + "/courses/{id}/delete", AllowManage, courseDeleteConfirm},
		{nameCourseDelete, del, p + "/courses/{id}", AllowManage, courseDelete},
		{nameCourseTeacherAdd, post, p + "/courses/{id}/teachers", AllowManage, courseTeacherAdd},
		{nameCourseTeacherDelete, post, p + "/courses/{id}/teachers/{teacher_id}/delete", AllowManage, courseTeacherDelete},
		{nameTeachersList, get, p + "/teachers", AllowView, teachersList},
		{nameTeachersListQuery, qry, p + "/teachers", AllowView, teachersList},
		{nameTeachersNew, get, p + "/teachers/new", AllowManage, teachersNew},
		{nameTeachersCreate, post, p + "/teachers", AllowManage, teachersCreate},
		{nameTeacherDetail, get, p + "/teachers/{id}", AllowView, teacherDetail},
		{nameTeacherEdit, get, p + "/teachers/{id}/edit", AllowManage, teacherEdit},
		{nameTeacherUpdate, put, p + "/teachers/{id}", AllowManage, teacherUpdate},
		{nameTeacherDeleteConfirm, get, p + "/teachers/{id}/delete", AllowManage, teacherDeleteConfirm},
		{nameTeacherDelete, del, p + "/teachers/{id}", AllowManage, teacherDelete},
	}
}

func installRoutes(app *core.App) error {
	for _, spec := range routeSpecs() {
		if _, err := httplib.Mount(app, routeOwner, spec.name, spec.method, spec.path, guardedHandler(spec.allow, spec.handle)); err != nil {
			return err
		}
		if spec.method == http.MethodGet || spec.method == httplib.MethodQuery {
			if _, err := httplib.Mount(app, routeOwner, spec.name+"_partial", spec.method, httplib.PartialPath(spec.path), guardedHandler(spec.allow, spec.handle)); err != nil {
				return err
			}
		}
		if spec.method == http.MethodGet {
			if _, err := httplib.Mount(app, routeOwner, spec.name+"_nav", spec.method, httplib.NavPath(spec.path), guardedHandler(spec.allow, spec.handle)); err != nil {
				return err
			}
		}
	}
	return nil
}

func guardedHandler(allow string, handle handlerFunc) func(*core.App) (http.Handler, error) {
	return func(a *core.App) (http.Handler, error) {
		guard, ok := a.GetItem[func(*core.App, http.Handler) http.Handler]("users", "guards", "auth")
		if !ok || guard == nil {
			return nil, fmt.Errorf("users guard \"auth\" not found in the app bus")
		}
		inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			actor, ok := common.ActorFromBus(a, r.Context())
			if !ok {
				http.Error(w, "unauthenticated", http.StatusUnauthorized)
				return
			}
			if !actor.Superuser && !usersLib.Allowed(a, allow, actor.Role) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			handle(a, w, r)
		})
		return guard(a, inner), nil
	}
}

func routePath(app *core.App, name string, values ...string) string {
	return common.RoutePath(app, routeOwner, name, values...)
}
