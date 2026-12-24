package lib

import (
	"github.com/lariv-in/lariv/core"
	bankaccounts "github.com/lariv-in/lariv/plugins/bank_accounts/lib"
	companies "github.com/lariv-in/lariv/plugins/companies/lib"
	contacts "github.com/lariv-in/lariv/plugins/contacts/lib"
	crm "github.com/lariv-in/lariv/plugins/crm/lib"
	dashboard "github.com/lariv-in/lariv/plugins/dashboard/lib"
	financeaccounts "github.com/lariv-in/lariv/plugins/finance_accounts/lib"
	financecreditnotes "github.com/lariv-in/lariv/plugins/finance_creditnotes/lib"
	financeinvoices "github.com/lariv-in/lariv/plugins/finance_invoices/lib"
	financepayments "github.com/lariv-in/lariv/plugins/finance_payments/lib"
	financeproducts "github.com/lariv-in/lariv/plugins/finance_products/lib"
	financepurchases "github.com/lariv-in/lariv/plugins/finance_purchases/lib"
	financetaxes "github.com/lariv-in/lariv/plugins/finance_taxes/lib"
	financeparties "github.com/lariv-in/lariv/plugins/finance_transacting_parties/lib"
	hr "github.com/lariv-in/lariv/plugins/hr/lib"
	hrattendance "github.com/lariv-in/lariv/plugins/hr_attendance/lib"
	hrholidays "github.com/lariv-in/lariv/plugins/hr_holidays/lib"
	hrleaves "github.com/lariv-in/lariv/plugins/hr_leaves/lib"
	hrovertime "github.com/lariv-in/lariv/plugins/hr_overtime/lib"
	inventory "github.com/lariv-in/lariv/plugins/inventory/lib"
	academicslib "github.com/lariv-in/lariv/plugins/school_academics/lib"
	attendancelib "github.com/lariv-in/lariv/plugins/school_attendance/lib"
	common "github.com/lariv-in/lariv/plugins/school_common/lib"
	examslib "github.com/lariv-in/lariv/plugins/school_exams/lib"
	studentslib "github.com/lariv-in/lariv/plugins/school_students/lib"
	tasks "github.com/lariv-in/lariv/plugins/tasks/lib"
	todo "github.com/lariv-in/lariv/plugins/todo/lib"
	transactingparty "github.com/lariv-in/lariv/plugins/transacting_party/lib"
	usersLib "github.com/lariv-in/lariv/plugins/users/lib"
	website "github.com/lariv-in/lariv/plugins/website/lib"
)

const (
	tileAccounting   = "lariv.finance_accounts"
	tileTasks        = "p_tasks"
	tileHR           = "p_hr"
	tileInventory    = "p_inventory"
	tileContacts     = "lariv.contacts"
	tileCompanies    = "lariv.companies"
	tileBankAccounts = "lariv.bank_accounts"
	tileCRM          = "lariv.crm"
	tileToDo         = "p_todo"
	tileDocuments    = "lariv.documents"
	tileWebsite      = "lariv.website"
	tileUsers        = "lariv.users"
)

// Install registers the school roles and configures allowlists and dashboard launchpad tiles.
func Install(app *core.App) error {
	roles := []usersLib.Role{
		{Name: common.RolePrincipal, Title: "Principal", Description: "Full access to every school app and administration tool.", IsSuperuser: true},
		{Name: common.RoleSchoolAdmin, Title: "School Admin", Description: "Academics, Students, Attendance, Exams, HR, CRM, Documents, Website, Inventory, Tasks, and Users."},
		{Name: common.RoleAccountant, Title: "Accountant", Description: "Fee accounting, invoices, payments, bank accounts, student directory (view), HR self-service, and tasks."},
		{Name: common.RoleTeacher, Title: "Teacher", Description: "Academics, Students (assigned classes), Attendance marking, Exams & grades, HR self-service, Tasks, and ToDo."},
		{Name: common.RoleAdmissions, Title: "Admissions Counselor", Description: "Admissions CRM, contacts, student admissions, academics (view), Tasks, and ToDo."},
		{Name: common.RoleLibrarian, Title: "Librarian", Description: "Library & lab inventory, students (view), HR self-service, and Tasks."},
		{Name: common.RoleStudent, Title: "Student", Description: "Personal portal view of academics, profile, attendance, and published exam report cards."},
		{Name: common.RoleParent, Title: "Parent / Guardian", Description: "Portal view of linked child's profile, attendance, and published exam report cards."},
	}
	for _, r := range roles {
		if err := usersLib.RegisterRole(app, r); err != nil {
			return err
		}
	}

	hrSelfAllow := []string{hr.AllowHrHome, hrholidays.AllowView, hrattendance.AllowView, hrleaves.AllowView, hrovertime.AllowView}
	schoolAdminAllow := append([]string{
		academicslib.AllowView, academicslib.AllowManage,
		studentslib.AllowView, studentslib.AllowManage,
		attendancelib.AllowView, attendancelib.AllowMark,
		examslib.AllowView, examslib.AllowManage,
		hr.AllowHrPeopleView, hr.AllowEmployeeMutate, hr.AllowExEmployeeMutate, hr.AllowHrPrefsAdmin,
		crm.AllowAccess, contacts.AllowAccess, companies.AllowAccess, transactingparty.AllowAccess,
		inventory.AllowView, inventory.AllowMutate,
		tasks.AllowView, tasks.AllowMutate, todo.AllowAccess,
		"list", "new", "user", "user_edit", usersLib.AllowSelect,
	}, hrSelfAllow...)
	schoolAdminTiles := []string{
		academicslib.DashboardAppKey, studentslib.DashboardAppKey, attendancelib.DashboardAppKey, examslib.DashboardAppKey,
		tileHR, tileCRM, tileContacts, tileCompanies, tileDocuments, tileWebsite, tileInventory, tileTasks, tileToDo, tileUsers,
	}
	if err := grant(app, common.RoleSchoolAdmin, schoolAdminAllow, schoolAdminTiles); err != nil {
		return err
	}
	website.SetAllowedRoles(app, []string{usersLib.RoleAdmin, common.RoleSchoolAdmin, common.RolePrincipal})

	accountantAllow := append([]string{
		financeaccounts.AllowAccess, financeinvoices.AllowAccess, financepayments.AllowAccess,
		financeproducts.AllowAccess, financetaxes.AllowAccess, financepurchases.AllowAccess,
		financecreditnotes.AllowAccess, financeparties.AllowAccess,
		companies.AllowAccess, bankaccounts.AllowAccess, contacts.AllowAccess, transactingparty.AllowAccess,
		studentslib.AllowView, tasks.AllowView, tasks.AllowMutate, usersLib.AllowSelect,
	}, hrSelfAllow...)
	accountantTiles := []string{
		tileAccounting, studentslib.DashboardAppKey, tileContacts, tileCompanies, tileBankAccounts, tileHR, tileTasks,
	}
	if err := grant(app, common.RoleAccountant, accountantAllow, accountantTiles); err != nil {
		return err
	}

	teacherAllow := append([]string{
		academicslib.AllowView, studentslib.AllowView,
		attendancelib.AllowView, attendancelib.AllowMark,
		examslib.AllowView, examslib.AllowManage,
		tasks.AllowView, tasks.AllowMutate, todo.AllowAccess, usersLib.AllowSelect,
	}, hrSelfAllow...)
	teacherTiles := []string{
		academicslib.DashboardAppKey, studentslib.DashboardAppKey, attendancelib.DashboardAppKey, examslib.DashboardAppKey,
		tileHR, tileTasks, tileToDo,
	}
	if err := grant(app, common.RoleTeacher, teacherAllow, teacherTiles); err != nil {
		return err
	}

	admissionsAllow := append([]string{
		crm.AllowAccess, contacts.AllowAccess, companies.AllowAccess, transactingparty.AllowAccess,
		studentslib.AllowView, studentslib.AllowManage, academicslib.AllowView,
		tasks.AllowView, tasks.AllowMutate, todo.AllowAccess, usersLib.AllowSelect,
	}, hrSelfAllow...)
	admissionsTiles := []string{
		tileCRM, studentslib.DashboardAppKey, academicslib.DashboardAppKey, tileContacts, tileHR, tileTasks, tileToDo,
	}
	if err := grant(app, common.RoleAdmissions, admissionsAllow, admissionsTiles); err != nil {
		return err
	}

	librarianAllow := append([]string{
		inventory.AllowView, inventory.AllowMutate,
		studentslib.AllowView, tasks.AllowView, tasks.AllowMutate, usersLib.AllowSelect,
	}, hrSelfAllow...)
	librarianTiles := []string{tileInventory, studentslib.DashboardAppKey, tileHR, tileTasks}
	if err := grant(app, common.RoleLibrarian, librarianAllow, librarianTiles); err != nil {
		return err
	}

	studentAllow := []string{academicslib.AllowView, studentslib.AllowView, attendancelib.AllowView, examslib.AllowView}
	studentTiles := []string{academicslib.DashboardAppKey, studentslib.DashboardAppKey, attendancelib.DashboardAppKey, examslib.DashboardAppKey}
	if err := grant(app, common.RoleStudent, studentAllow, studentTiles); err != nil {
		return err
	}

	parentAllow := []string{studentslib.AllowView, attendancelib.AllowView, examslib.AllowView}
	parentTiles := []string{studentslib.DashboardAppKey, attendancelib.DashboardAppKey, examslib.DashboardAppKey}
	if err := grant(app, common.RoleParent, parentAllow, parentTiles); err != nil {
		return err
	}

	return nil
}

func grant(app *core.App, role string, allowlists, tiles []string) error {
	for _, name := range allowlists {
		if err := usersLib.GrantAllowlist(app, name, role); err != nil {
			return err
		}
	}
	for _, key := range tiles {
		if err := dashboard.GrantTileRole(app, key, role); err != nil {
			return err
		}
	}
	return nil
}
