package lib

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func (s *seedState) seedERP(ctx context.Context) error {
	// 1. Company (Aravalli Public School)
	var companyID int64
	err := s.pool.QueryRow(ctx, `SELECT id FROM companies.companies WHERE name = 'Aravalli Public School' LIMIT 1`).Scan(&companyID)
	if errors.Is(err, pgx.ErrNoRows) {
		_ = s.pool.QueryRow(ctx, `
			INSERT INTO companies.companies (created_at, updated_at, name, address_line_1, city, pincode, state, phone, email, website)
			VALUES ($1, $1, 'Aravalli Public School', 'Sector 14, Dwarka', 'New Delhi', '110078', 'Delhi', '+911128001234', 'office@aravallischool.edu.in', 'https://aravallischool.edu.in')
			RETURNING id`, s.now).Scan(&companyID)
	}

	// 2. Finance Currency (INR, ISO 356) & Chart of Accounts
	var inrID int64
	err = s.pool.QueryRow(ctx, `SELECT id FROM finance_accounts.currencies WHERE code = 356`).Scan(&inrID)
	if errors.Is(err, pgx.ErrNoRows) {
		if err := s.pool.QueryRow(ctx, `
			INSERT INTO finance_accounts.currencies (created_at, updated_at, code, name, symbol, minor_unit)
			VALUES ($1, $1, 356, 'Indian Rupee', '₹', 2) RETURNING id`, s.now).Scan(&inrID); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO finance_accounts.accounting_preferences (id, created_at, updated_at, default_currency_id)
		VALUES (1, $1, $1, $2)
		ON CONFLICT (id) DO UPDATE SET default_currency_id = COALESCE(finance_accounts.accounting_preferences.default_currency_id, EXCLUDED.default_currency_id)`,
		s.now, inrID)

	acctIDs := map[int]int64{}
	accounts := []struct {
		code int
		name string
		typ  string
	}{
		{1010, "Cash & Bank — Fee Account", "Debit"},
		{1200, "Student Fees Receivable", "Debit"},
		{4010, "Tuition Fee Income", "Credit"},
		{4020, "Admission & Development Fee Income", "Credit"},
		{4030, "Transport Fee Income", "Credit"},
		{5010, "Staff Salaries Expense", "Debit"},
	}
	for _, a := range accounts {
		var id int64
		err := s.pool.QueryRow(ctx, `SELECT id FROM finance_accounts.accounts WHERE code = $1`, a.code).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			if err := s.pool.QueryRow(ctx, `
				INSERT INTO finance_accounts.accounts (created_at, updated_at, name, code, is_group, balance_type)
				VALUES ($1, $1, $2, $3, false, $4::finance_accounts.balance_type) RETURNING id`,
				s.now, a.name, a.code, a.typ).Scan(&id); err != nil {
				return err
			}
			s.stats.Accounts++
		} else if err != nil {
			return err
		}
		acctIDs[a.code] = id
	}

	var journalID int64
	err = s.pool.QueryRow(ctx, `SELECT id FROM finance_accounts.journals WHERE name = 'Fee Receipts Journal' LIMIT 1`).Scan(&journalID)
	if errors.Is(err, pgx.ErrNoRows) {
		if err := s.pool.QueryRow(ctx, `
			INSERT INTO finance_accounts.journals (created_at, updated_at, name, is_active, is_mutable, currency_id)
			VALUES ($1, $1, 'Fee Receipts Journal', true, true, $2) RETURNING id`, s.now, inrID).Scan(&journalID); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	// 3. Fee Products (INR)
	products := []struct {
		name, remarks, formula string
	}{
		{"Quarterly Tuition Fee (Classes IX–XII)", "Standard quarterly tuition fee", "18500"},
		{"Annual Development Fee", "Infrastructure, lab & library development", "12000"},
		{"School Bus Transport Fee", "Quarterly zone-1 route fee", "4500"},
	}
	prodIDs := map[string]int64{}
	for _, p := range products {
		var id int64
		err := s.pool.QueryRow(ctx, `SELECT id FROM finance_products.products WHERE name = $1 LIMIT 1`, p.name).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			if err := s.pool.QueryRow(ctx, `
				INSERT INTO finance_products.products (created_at, updated_at, product_kind, name, remarks, sales_price_formula)
				VALUES ($1, $1, 'Services'::finance_products.product_kind, $2, $3, $4) RETURNING id`,
				s.now, p.name, p.remarks, p.formula).Scan(&id); err != nil {
				return err
			}
			s.stats.Products++
		} else if err != nil {
			return err
		}
		prodIDs[p.name] = id
	}

	// 4. Sample Posted Fee Invoices (balanced journal entries, realistic statuses)
	invSpecs := []struct {
		number, guardianEmail, productName, status string
		amount                                     float64
	}{
		{"FEE/2026-27/0001", "anil.mehta@parent.aravallischool.edu.in", "Quarterly Tuition Fee (Classes IX–XII)", "Paid", 18500},
		{"FEE/2026-27/0002", "sanjay.kapoor@example.in", "Quarterly Tuition Fee (Classes IX–XII)", "Partially Paid", 18500},
		{"FEE/2026-27/0003", "harpreet.singh@example.in", "Annual Development Fee", "Sent", 12000},
		{"FEE/2026-27/0004", "deepak.bansal@example.in", "School Bus Transport Fee", "Paid", 4500},
		{"FEE/2026-27/0005", "anil.mehta@parent.aravallischool.edu.in", "School Bus Transport Fee", "Sent", 4500},
	}
	for i, inv := range invSpecs {
		var exists int64
		if err := s.pool.QueryRow(ctx, `SELECT id FROM finance_invoices.posted_invoices WHERE number = $1`, inv.number).Scan(&exists); err == nil {
			_, _ = s.pool.Exec(ctx, `UPDATE finance_invoices.posted_invoices SET status = $1::finance_invoices.invoice_status WHERE id = $2 AND status = 'Not Sent'`, inv.status, exists)
			continue
		}
		partyID := s.partyByEmail[inv.guardianEmail]
		if partyID == 0 {
			continue
		}
		var srcID, jeID, jeCreditID, invID int64
		if err := s.pool.QueryRow(ctx, `INSERT INTO finance_accounts.source_docs (created_at, updated_at, source_doc_type, source_doc_id) VALUES ($1, $1, 'posted_invoice', $2) RETURNING id`, s.now, int64(9000+i)).Scan(&srcID); err != nil {
			return err
		}
		if err := s.pool.QueryRow(ctx, `INSERT INTO finance_accounts.journal_entries (created_at, updated_at, datetime, source_doc_id, journal_id) VALUES ($1, $1, $1, $2, $3) RETURNING id`, s.now, srcID, journalID).Scan(&jeID); err != nil {
			return err
		}
		// Debit Receivable, Credit Tuition Fee Income
		if _, err := s.pool.Exec(ctx, `INSERT INTO finance_accounts.journal_entry_items (created_at, updated_at, datetime, account_id, amount, journal_entry_id) VALUES ($1, $1, $1, $2, $3, $4)`, s.now, acctIDs[1200], inv.amount, jeID); err != nil {
			return err
		}
		if err := s.pool.QueryRow(ctx, `INSERT INTO finance_accounts.journal_entry_items (created_at, updated_at, datetime, account_id, amount, journal_entry_id) VALUES ($1, $1, $1, $2, $3, $4) RETURNING id`, s.now, acctIDs[4010], -inv.amount, jeID).Scan(&jeCreditID); err != nil {
			return err
		}
		if err := s.pool.QueryRow(ctx, `
			INSERT INTO finance_invoices.posted_invoices (created_at, updated_at, posted_at, number, journal_id, datetime, transacting_party_id, journal_entry_id, status, remarks)
			VALUES ($1, $1, $1, $2, $3, $1, $4, $5, $6::finance_invoices.invoice_status, 'Academic Session 2026-27 Fee') RETURNING id`,
			s.now, inv.number, journalID, partyID, jeID, inv.status).Scan(&invID); err != nil {
			return err
		}
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO finance_invoices.posted_invoice_lines (created_at, updated_at, posted_invoice_id, product_id, product_name, rate, quantity, pre_tax_amount, journal_entry_item_id)
			VALUES ($1, $1, $2, $3, $4, $5, 1, $5, $6)`,
			s.now, invID, prodIDs[inv.productName], inv.productName, inv.amount, jeCreditID); err != nil {
			return err
		}
		s.stats.Invoices++
	}

	// 5. Admissions CRM Leads
	counselorID := s.usersByEmail["admissions@aravallischool.edu.in"]
	leads := []struct {
		name, email, phone, source, notes string
	}{
		{"Sandeep Chauhan", "sandeep.chauhan@prospect.in", "+919871100001", "Website", "Inquiry for Class VI admission (2027-28)"},
		{"Meenakshi Roy", "meenakshi.roy@prospect.in", "+919871100002", "Referral", "Sibling of existing Class X student"},
		{"Vivek Tandon", "vivek.tandon@prospect.in", "+919871100003", "Walk-in", "Campus tour requested for Class I"},
		{"Shalini Nanda", "shalini.nanda@prospect.in", "+919871100004", "Website", "Transfer from Mumbai, needs Class IX seat"},
		{"Ritu Bajaj", "ritu.bajaj@prospect.in", "+919871100005", "Social Media", "Class XI Science stream inquiry"},
		{"Ashok Pillai", "ashok.pillai@prospect.in", "+919871100006", "Referral", "Class III admission with bus transport"},
	}
	for _, l := range leads {
		partyID, err := s.ensureGuardianParty(ctx, l.name, l.email, l.phone)
		if err != nil {
			return err
		}
		var exists int64
		if err := s.pool.QueryRow(ctx, `SELECT id FROM crm.leads WHERE transacting_party_id = $1 LIMIT 1`, partyID).Scan(&exists); err == nil {
			continue
		}
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO crm.leads (created_at, updated_at, transacting_party_id, source, notes, assigned_to_id)
			VALUES ($1, $1, $2, $3, $4, $5)`, s.now, partyID, l.source, l.notes, counselorID); err != nil {
			return err
		}
		s.stats.Leads++
	}

	// 6. Inventory (Library & Labs)
	stocks := []struct {
		name, qtyType, unit string
	}{
		{"NCERT Mathematics Class X Textbook", "count", "Copies"},
		{"NCERT Physics Part I Class XII", "count", "Copies"},
		{"Compound Microscope (Lab)", "count", "Units"},
		{"Chemistry Beaker Set (250ml)", "count", "Sets"},
		{"Classroom Smart Projector", "count", "Units"},
	}
	for _, st := range stocks {
		var exists int64
		if err := s.pool.QueryRow(ctx, `SELECT id FROM inventory.inventory_stocks WHERE name = $1 LIMIT 1`, st.name).Scan(&exists); err == nil {
			continue
		}
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO inventory.inventory_stocks (created_at, updated_at, name, qty_type, qty_unit)
			VALUES ($1, $1, $2, $3, $4)`, s.now, st.name, st.qtyType, st.unit); err != nil {
			return err
		}
		s.stats.Stocks++
	}

	// 7. Operational Tasks
	var statusID int64
	err = s.pool.QueryRow(ctx, `SELECT id FROM tasks.task_statuses WHERE name = 'Open' LIMIT 1`).Scan(&statusID)
	if errors.Is(err, pgx.ErrNoRows) {
		if err := s.pool.QueryRow(ctx, `INSERT INTO tasks.task_statuses (created_at, updated_at, name, color) VALUES ($1, $1, 'Open', 255) RETURNING id`, s.now).Scan(&statusID); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	tasksList := []struct {
		path, title, desc string
		daysDue           int
	}{
		{"aps_1", "Finalize Half-Yearly Report Cards", "Review grades and publish Class X & XII report cards", 3},
		{"aps_2", "Annual Day Stage & Sound Booking", "Coordinate auditorium setup and vendor quote", 14},
		{"aps_3", "Fire Safety Mock Drill", "Schedule campus-wide evacuation drill with Delhi Fire Service", 10},
		{"aps_4", "CBSE Affiliation Renewal Packet", "Compile lab safety and faculty qualification certificates", 21},
		{"aps_5", "Library Stock Audit", "Reconcile NCERT textbooks issued for Term 1", 7},
	}
	for _, t := range tasksList {
		var exists int64
		if err := s.pool.QueryRow(ctx, `SELECT id FROM tasks.tasks WHERE path = $1::public.ltree`, t.path).Scan(&exists); err == nil {
			continue
		}
		due := s.now.AddDate(0, 0, t.daysDue)
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO tasks.tasks (created_at, updated_at, title, description, assigned_to_id, created_by_id, status_id, priority, due_datetime, path)
			VALUES ($1, $1, $2, $3, $4, $4, $5, 1, $6, $7::public.ltree)`,
			s.now, t.title, t.desc, s.adminUserID, statusID, due, t.path); err != nil {
			return fmt.Errorf("insert task %s: %w", t.path, err)
		}
		s.stats.Tasks++
	}
	return nil
}
