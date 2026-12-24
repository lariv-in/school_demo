package lib

import (
	"github.com/google/uuid"
	"github.com/lariv-in/lariv/core"
	bankaccountslib "github.com/lariv-in/lariv/plugins/bank_accounts/lib"
	companieslib "github.com/lariv-in/lariv/plugins/companies/lib"
	contactslib "github.com/lariv-in/lariv/plugins/contacts/lib"
	crmlib "github.com/lariv-in/lariv/plugins/crm/lib"
	dashboardlib "github.com/lariv-in/lariv/plugins/dashboard/lib"
	documentslib "github.com/lariv-in/lariv/plugins/documents/lib"
	financeaccountslib "github.com/lariv-in/lariv/plugins/finance_accounts/lib"
	financecreditnoteslib "github.com/lariv-in/lariv/plugins/finance_creditnotes/lib"
	financeinvoiceslib "github.com/lariv-in/lariv/plugins/finance_invoices/lib"
	financepaymentslib "github.com/lariv-in/lariv/plugins/finance_payments/lib"
	financeproductslib "github.com/lariv-in/lariv/plugins/finance_products/lib"
	financepurchaseslib "github.com/lariv-in/lariv/plugins/finance_purchases/lib"
	financetaxeslib "github.com/lariv-in/lariv/plugins/finance_taxes/lib"
	financetransactingpartieslib "github.com/lariv-in/lariv/plugins/finance_transacting_parties/lib"
	hrlib "github.com/lariv-in/lariv/plugins/hr/lib"
	hrattendancelib "github.com/lariv-in/lariv/plugins/hr_attendance/lib"
	hrholidayslib "github.com/lariv-in/lariv/plugins/hr_holidays/lib"
	hrleaveslib "github.com/lariv-in/lariv/plugins/hr_leaves/lib"
	hrovertimelib "github.com/lariv-in/lariv/plugins/hr_overtime/lib"
	inventorylib "github.com/lariv-in/lariv/plugins/inventory/lib"
	academicslib "github.com/lariv-in/lariv/plugins/school_academics/lib"
	attendancelib "github.com/lariv-in/lariv/plugins/school_attendance/lib"
	examslib "github.com/lariv-in/lariv/plugins/school_exams/lib"
	studentslib "github.com/lariv-in/lariv/plugins/school_students/lib"
	taskslib "github.com/lariv-in/lariv/plugins/tasks/lib"
	todolib "github.com/lariv-in/lariv/plugins/todo/lib"
	transactingpartylib "github.com/lariv-in/lariv/plugins/transacting_party/lib"
	userslib "github.com/lariv-in/lariv/plugins/users/lib"
	websitelib "github.com/lariv-in/lariv/plugins/website/lib"
)

var RegisterPhaseMeta = core.PhaseMeta{
	Name:        "lariv.school_roles.register",
	Version:     "v0.0.1",
	Fingerprint: uuid.MustParse("3a4b5c6d-7e8f-49a0-b12c-3d4e5f6a7b8c"),
	Url:         "https://github.com/lariv-in/lariv/plugins/school_roles",
}

func GetPlugin() core.Plugin {
	return core.Plugin{
		Name:        "lariv.school_roles",
		Version:     "v0.0.1",
		Fingerprint: uuid.MustParse("4b5c6d7e-8f9a-40b1-823d-4e5f6a7b8c9d"),
		Url:         "https://github.com/lariv-in/lariv/plugins/school_roles",
		Dependencies: []core.PluginMeta{
			meta("lariv.users", "7edd2810-b778-4441-84b1-d25c3b25ea47", "https://github.com/lariv-in/lariv/plugins/users"),
			meta("lariv.dashboard", "cd33d91e-9170-4796-9cd0-7f71a9b6dd3e", "https://github.com/lariv-in/lariv/plugins/dashboard"),
			meta("lariv.finance_accounts", "aead75db-d96a-4b23-aa6b-258a52e758b9", "https://github.com/lariv-in/lariv/plugins/finance_accounts"),
			meta("lariv.finance_invoices", "0c5955d2-1cdc-471b-a94a-8f8c704d72c6", "https://github.com/lariv-in/lariv/plugins/finance_invoices"),
			meta("lariv.finance_payments", "bc83ea11-b0e2-45fb-83bc-40abb6a4b81b", "https://github.com/lariv-in/lariv/plugins/finance_payments"),
			meta("lariv.finance_products", "32987a82-435d-4899-8d88-5c2e41fe37a4", "https://github.com/lariv-in/lariv/plugins/finance_products"),
			meta("lariv.finance_taxes", "9559bb24-fe18-4ee4-a0a2-2c912eb1f31a", "https://github.com/lariv-in/lariv/plugins/finance_taxes"),
			meta("lariv.finance_purchases", "695a64db-1c3e-4a7d-8e02-ead58e788af0", "https://github.com/lariv-in/lariv/plugins/finance_purchases"),
			meta("lariv.finance_creditnotes", "9a962de3-b7bc-41b4-b0d2-c56714353ef3", "https://github.com/lariv-in/lariv/plugins/finance_creditnotes"),
			meta("lariv.finance_transacting_parties", "b7a3ca88-cca3-4d66-8d8d-40dc156e8d82", "https://github.com/lariv-in/lariv/plugins/finance_transacting_parties"),
			meta("lariv.companies", "332f61c9-30eb-4840-919e-6ed77db50542", "https://github.com/lariv-in/lariv/plugins/companies"),
			meta("lariv.bank_accounts", "59165b39-004a-446d-a5f0-9da3f956fdcb", "https://github.com/lariv-in/lariv/plugins/bank_accounts"),
			meta("lariv.contacts", "d5be0c53-600e-45c9-9299-646209a8d13e", "https://github.com/lariv-in/lariv/plugins/contacts"),
			meta("lariv.transacting_party", "7c277483-50aa-40cd-86ec-12a56c829a91", "https://github.com/lariv-in/lariv/plugins/transacting_party"),
			meta("lariv.crm", "55507b4a-b9a6-4f14-a091-a3b994408113", "https://github.com/lariv-in/lariv/plugins/crm"),
			meta("lariv.inventory", "0c29c0e8-890a-4980-9c0c-4aeb4567165e", "https://github.com/lariv-in/lariv/plugins/inventory"),
			meta("lariv.tasks", "845d7fba-8407-42af-b1f1-8d6de384af56", "https://github.com/lariv-in/lariv/plugins/tasks"),
			meta("lariv.todo", "35f59359-9825-43fe-b383-95df9c73f9cd", "https://github.com/lariv-in/lariv/plugins/todo"),
			meta("lariv.documents", "ab608158-26ad-4680-9dbb-5bccc047e373", "https://github.com/lariv-in/lariv/plugins/documents"),
			meta("lariv.website", "e4cf284a-e717-4ae0-8f84-6eff367b317d", "https://github.com/lariv-in/lariv/plugins/website"),
			meta("lariv.hr", "d8021f80-2c78-4979-b5a1-716ab84d74f1", "https://github.com/lariv-in/lariv/plugins/hr"),
			meta("lariv.hr_holidays", "d1700691-b58f-4c52-b1ac-0246219b02d1", "https://github.com/lariv-in/lariv/plugins/hr_holidays"),
			meta("lariv.hr_attendance", "78a8bf88-c55b-433d-9be0-a1357b04fe29", "https://github.com/lariv-in/lariv/plugins/hr_attendance"),
			meta("lariv.hr_leaves", "550b5ca1-4378-428d-be64-9d3ea47fa47b", "https://github.com/lariv-in/lariv/plugins/hr_leaves"),
			meta("lariv.hr_overtime", "568fc6b5-71b1-4d3c-9967-7bc8c47aa5b0", "https://github.com/lariv-in/lariv/plugins/hr_overtime"),
			meta("lariv.school_common", "c3e7a102-8b4f-4d91-a6e2-1f0d9c8b7a61", "https://github.com/lariv-in/lariv/plugins/school_common"),
			meta("lariv.school_academics", "5e6f7a8b-9c0d-41e2-bf3a-5b6c7d8e9f0a", "https://github.com/lariv-in/lariv/plugins/school_academics"),
			meta("lariv.school_students", "8b9c0d1e-2f3a-44b5-ac6d-8e9f0a1b2c3d", "https://github.com/lariv-in/lariv/plugins/school_students"),
			meta("lariv.school_attendance", "0d1e2f3a-4b5c-46d7-8e9f-0a1b2c3d4e5f", "https://github.com/lariv-in/lariv/plugins/school_attendance"),
			meta("lariv.school_exams", "2f3a4b5c-6d7e-48f9-a01b-2c3d4e5f6a7b", "https://github.com/lariv-in/lariv/plugins/school_exams"),
		},
		Register: []core.Phase{{
			PhaseInterface: RegisterPhase{},
			PhaseMeta:      RegisterPhaseMeta,
			Dependencies: []core.PhaseMeta{
				userslib.RegisterPhaseMeta,
				dashboardlib.ProvideAppsPhaseMeta,
				dashboardlib.RegisterPhaseMeta,
				financeaccountslib.ProvidePhaseMeta,
				financeaccountslib.RegisterPhaseMeta,
				financeinvoiceslib.ProvidePhaseMeta,
				financeinvoiceslib.RegisterPhaseMeta,
				financepaymentslib.RegisterPhaseMeta,
				financeproductslib.RegisterPhaseMeta,
				financetaxeslib.RegisterPhaseMeta,
				financepurchaseslib.ProvidePhaseMeta,
				financepurchaseslib.RegisterPhaseMeta,
				financecreditnoteslib.RegisterPhaseMeta,
				financetransactingpartieslib.ProvidePhaseMeta,
				financetransactingpartieslib.RegisterPhaseMeta,
				companieslib.ProvideCompaniesPhaseMeta,
				companieslib.RegisterPhaseMeta,
				bankaccountslib.RegisterPhaseMeta,
				contactslib.RegisterPhaseMeta,
				transactingpartylib.RegisterPhaseMeta,
				crmlib.RegisterPhaseMeta,
				inventorylib.ProvidePhaseMeta,
				inventorylib.RegisterPhaseMeta,
				taskslib.RegisterPhaseMeta,
				todolib.RegisterPhaseMeta,
				documentslib.RegisterPhaseMeta,
				websitelib.RegisterPhaseMeta,
				hrlib.ProvidePhaseMeta,
				hrlib.RegisterPhaseMeta,
				hrholidayslib.RegisterPhaseMeta,
				hrattendancelib.RegisterPhaseMeta,
				hrleaveslib.RegisterPhaseMeta,
				hrovertimelib.RegisterPhaseMeta,
				academicslib.RegisterPhaseMeta,
				studentslib.RegisterPhaseMeta,
				attendancelib.RegisterPhaseMeta,
				examslib.RegisterPhaseMeta,
			},
		}},
	}
}

func meta(name, fp, url string) core.PluginMeta {
	return core.PluginMeta{Name: name, Version: "v0.0.1", Fingerprint: uuid.MustParse(fp), Url: url}
}
