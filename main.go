package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/pprof"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/lariv-in/lariv/core"

	addresses "github.com/lariv-in/lariv/plugins/addresses/lib"
	bank_accounts "github.com/lariv-in/lariv/plugins/bank_accounts/lib"
	commands "github.com/lariv-in/lariv/plugins/commands/lib"
	companies "github.com/lariv-in/lariv/plugins/companies/lib"
	companies_script_env "github.com/lariv-in/lariv/plugins/companies_script_env/lib"
	config "github.com/lariv-in/lariv/plugins/config/lib"
	contacts "github.com/lariv-in/lariv/plugins/contacts/lib"
	contacts_script_env "github.com/lariv-in/lariv/plugins/contacts_script_env/lib"
	crm "github.com/lariv-in/lariv/plugins/crm/lib"
	crm_script_env "github.com/lariv-in/lariv/plugins/crm_script_env/lib"
	dashboard "github.com/lariv-in/lariv/plugins/dashboard/lib"
	demo_common "github.com/lariv-in/lariv/plugins/demo_common/lib"
	documents "github.com/lariv-in/lariv/plugins/documents/lib"
	documents_filesystem "github.com/lariv-in/lariv/plugins/documents_filesystem/lib"
	documents_script_env "github.com/lariv-in/lariv/plugins/documents_script_env/lib"
	filesystem "github.com/lariv-in/lariv/plugins/filesystem/lib"
	filesystem_sync "github.com/lariv-in/lariv/plugins/filesystem_sync/lib"
	filesystem_sync_archive "github.com/lariv-in/lariv/plugins/filesystem_sync_archive/lib"
	filesystem_sync_git "github.com/lariv-in/lariv/plugins/filesystem_sync_git/lib"
	finance_accounts "github.com/lariv-in/lariv/plugins/finance_accounts/lib"
	finance_accounts_script_env "github.com/lariv-in/lariv/plugins/finance_accounts_script_env/lib"
	finance_common "github.com/lariv-in/lariv/plugins/finance_common/lib"
	finance_creditnotes "github.com/lariv-in/lariv/plugins/finance_creditnotes/lib"
	finance_invoices "github.com/lariv-in/lariv/plugins/finance_invoices/lib"
	finance_invoices_log "github.com/lariv-in/lariv/plugins/finance_invoices_log/lib"
	finance_invoices_script_env "github.com/lariv-in/lariv/plugins/finance_invoices_script_env/lib"
	finance_payments "github.com/lariv-in/lariv/plugins/finance_payments/lib"
	finance_products "github.com/lariv-in/lariv/plugins/finance_products/lib"
	finance_products_script_env "github.com/lariv-in/lariv/plugins/finance_products_script_env/lib"
	finance_purchases "github.com/lariv-in/lariv/plugins/finance_purchases/lib"
	finance_purchases_script_env "github.com/lariv-in/lariv/plugins/finance_purchases_script_env/lib"
	finance_taxes "github.com/lariv-in/lariv/plugins/finance_taxes/lib"
	finance_taxes_script_env "github.com/lariv-in/lariv/plugins/finance_taxes_script_env/lib"
	finance_transacting_parties "github.com/lariv-in/lariv/plugins/finance_transacting_parties/lib"
	finance_transaction_documents "github.com/lariv-in/lariv/plugins/finance_transaction_documents/lib"
	hr "github.com/lariv-in/lariv/plugins/hr/lib"
	hr_attendance "github.com/lariv-in/lariv/plugins/hr_attendance/lib"
	hr_holidays "github.com/lariv-in/lariv/plugins/hr_holidays/lib"
	hr_id_cards "github.com/lariv-in/lariv/plugins/hr_id_cards/lib"
	hr_leaves "github.com/lariv-in/lariv/plugins/hr_leaves/lib"
	hr_overtime "github.com/lariv-in/lariv/plugins/hr_overtime/lib"
	hr_script_env "github.com/lariv-in/lariv/plugins/hr_script_env/lib"
	html_template "github.com/lariv-in/lariv/plugins/html_template/lib"
	http_server "github.com/lariv-in/lariv/plugins/http_server/lib"
	inventory "github.com/lariv-in/lariv/plugins/inventory/lib"
	lariv_aztec "github.com/lariv-in/lariv/plugins/lariv_aztec/lib"
	lariv_codemirror "github.com/lariv-in/lariv/plugins/lariv_codemirror/lib"
	lariv_formula "github.com/lariv-in/lariv/plugins/lariv_formula/lib"
	lariv_grapejs "github.com/lariv-in/lariv/plugins/lariv_grapejs/lib"
	lariv_jsondiff "github.com/lariv-in/lariv/plugins/lariv_jsondiff/lib"
	lariv_markdown "github.com/lariv-in/lariv/plugins/lariv_markdown/lib"
	lariv_milkdown "github.com/lariv-in/lariv/plugins/lariv_milkdown/lib"
	lariv_typst "github.com/lariv-in/lariv/plugins/lariv_typst/lib"
	llm_assistant "github.com/lariv-in/lariv/plugins/llm_assistant/lib"
	location "github.com/lariv-in/lariv/plugins/location/lib"
	logging "github.com/lariv-in/lariv/plugins/logging/lib"
	migration "github.com/lariv-in/lariv/plugins/migration/lib"
	net_rpc "github.com/lariv-in/lariv/plugins/net_rpc/lib"
	notifications "github.com/lariv-in/lariv/plugins/notifications/lib"
	otp "github.com/lariv-in/lariv/plugins/otp/lib"
	pgdb "github.com/lariv-in/lariv/plugins/pgdb/lib"
	phase_stream "github.com/lariv-in/lariv/plugins/phase_stream/lib"
	pwa "github.com/lariv-in/lariv/plugins/pwa/lib"
	school_academics "github.com/lariv-in/lariv/plugins/school_academics/lib"
	school_attendance "github.com/lariv-in/lariv/plugins/school_attendance/lib"
	school_common "github.com/lariv-in/lariv/plugins/school_common/lib"
	school_defaults "github.com/lariv-in/lariv/plugins/school_defaults/lib"
	school_exams "github.com/lariv-in/lariv/plugins/school_exams/lib"
	school_roles "github.com/lariv-in/lariv/plugins/school_roles/lib"
	school_seed "github.com/lariv-in/lariv/plugins/school_seed/lib"
	school_students "github.com/lariv-in/lariv/plugins/school_students/lib"
	script_env "github.com/lariv-in/lariv/plugins/script_env/lib"
	tasks "github.com/lariv-in/lariv/plugins/tasks/lib"
	todo "github.com/lariv-in/lariv/plugins/todo/lib"
	transacting_party "github.com/lariv-in/lariv/plugins/transacting_party/lib"
	transacting_party_script_env "github.com/lariv-in/lariv/plugins/transacting_party_script_env/lib"
	users "github.com/lariv-in/lariv/plugins/users/lib"
	web_components "github.com/lariv-in/lariv/plugins/web_components/lib"
	website "github.com/lariv-in/lariv/plugins/website/lib"
	website_script_env "github.com/lariv-in/lariv/plugins/website_script_env/lib"
)

func main() {
	startSignalProfiler("pprof/", time.Minute)
	plugins := []core.Plugin{
		phase_stream.GetPlugin(),
		html_template.GetPlugin(),
		config.GetPlugin(),
		commands.GetPlugin(),
		pgdb.GetPlugin(),
		migration.GetPlugin(),
		http_server.GetPlugin(),
		web_components.GetPlugin(),
		net_rpc.GetPlugin(),
		script_env.GetPlugin(),
		users.GetPlugin(),
		otp.GetPlugin(),
		dashboard.GetPlugin(),
		filesystem.GetPlugin(),
		filesystem_sync.GetPlugin(),
		filesystem_sync_archive.GetPlugin(),
		filesystem_sync_git.GetPlugin(),
		llm_assistant.GetPlugin(),
		location.GetPlugin(),
		logging.GetPlugin(),
		notifications.GetPlugin(),
		pwa.GetPlugin(),
		lariv_aztec.GetPlugin(),
		lariv_codemirror.GetPlugin(),
		lariv_formula.GetPlugin(),
		lariv_grapejs.GetPlugin(),
		lariv_jsondiff.GetPlugin(),
		lariv_markdown.GetPlugin(),
		lariv_milkdown.GetPlugin(),
		lariv_typst.GetPlugin(),
		addresses.GetPlugin(),
		bank_accounts.GetPlugin(),
		companies.GetPlugin(),
		companies_script_env.GetPlugin(),
		contacts.GetPlugin(),
		contacts_script_env.GetPlugin(),
		crm.GetPlugin(),
		crm_script_env.GetPlugin(),
		transacting_party.GetPlugin(),
		transacting_party_script_env.GetPlugin(),
		documents.GetPlugin(),
		documents_script_env.GetPlugin(),
		documents_filesystem.GetPlugin(),
		finance_common.GetPlugin(),
		finance_accounts.GetPlugin(),
		finance_accounts_script_env.GetPlugin(),
		finance_taxes.GetPlugin(),
		finance_taxes_script_env.GetPlugin(),
		finance_products.GetPlugin(),
		finance_products_script_env.GetPlugin(),
		finance_transacting_parties.GetPlugin(),
		finance_creditnotes.GetPlugin(),
		finance_payments.GetPlugin(),
		finance_invoices.GetPlugin(),
		finance_invoices_log.GetPlugin(),
		finance_invoices_script_env.GetPlugin(),
		finance_purchases.GetPlugin(),
		finance_purchases_script_env.GetPlugin(),
		finance_transaction_documents.GetPlugin(),
		hr.GetPlugin(),
		hr_attendance.GetPlugin(),
		hr_holidays.GetPlugin(),
		hr_id_cards.GetPlugin(),
		hr_leaves.GetPlugin(),
		hr_overtime.GetPlugin(),
		hr_script_env.GetPlugin(),
		inventory.GetPlugin(),
		tasks.GetPlugin(),
		todo.GetPlugin(),
		website.GetPlugin(),
		website_script_env.GetPlugin(),
		demo_common.GetPlugin(),
		school_common.GetPlugin(),
		school_defaults.GetPlugin(),
		school_academics.GetPlugin(),
		school_students.GetPlugin(),
		school_attendance.GetPlugin(),
		school_exams.GetPlugin(),
		school_roles.GetPlugin(),
		school_seed.GetPlugin(),
	}

	for _, p := range plugins {
		log.Printf("Loaded plugin: %s\n", p.Name)
	}

	if err := core.Run(plugins...); err != nil {
		log.Panic(err)
	}
}

func startSignalProfiler(outDir string, duration time.Duration) {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGUSR1)

	var running atomic.Bool

	go func() {
		for range sigCh {
			if !running.CompareAndSwap(false, true) {
				slog.Warn("CPU profile already in progress, ignoring SIGUSR1")
				continue
			}

			go func() {
				defer running.Store(false)

				if err := captureCPUProfile(outDir, duration); err != nil {
					slog.Error("CPU profile failed", "err", err)
				}
			}()
		}
	}()
}

func captureCPUProfile(outDir string, duration time.Duration) error {
	if err := os.MkdirAll(outDir, 0o750); err != nil {
		return fmt.Errorf("mkdir %s: %w", outDir, err)
	}

	tmpFile, err := os.CreateTemp(outDir, "cpu-*.pgo.tmp")
	if err != nil {
		return fmt.Errorf("create temp profile: %w", err)
	}
	tmpPath := tmpFile.Name()

	committed := false
	defer func() {
		if !committed {
			_ = tmpFile.Close()
			_ = os.Remove(tmpPath)
		}
	}()

	if err := pprof.StartCPUProfile(tmpFile); err != nil {
		return fmt.Errorf("start cpu profile: %w", err)
	}

	slog.Info("started CPU profile", "duration", duration)
	heapTicker := time.NewTicker(time.Second * 10)
	go func(ticker *time.Ticker) {
		for range ticker.C {
			_ = writeHeapProfile(outDir)
		}
	}(heapTicker)
	time.Sleep(duration)
	pprof.StopCPUProfile()
	heapTicker.Stop()

	if err := tmpFile.Sync(); err != nil {
		return fmt.Errorf("sync profile: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("close profile: %w", err)
	}

	finalPath := filepath.Join(outDir, fmt.Sprintf("cpu-%s.pgo", time.Now().UTC().Format("20060102T150405Z")))
	if err := os.Rename(tmpPath, finalPath); err != nil {
		return fmt.Errorf("rename profile: %w", err)
	}
	committed = true

	slog.Info("saved CPU profile", "path", finalPath)
	return nil
}

func writeHeapProfile(outDir string) error {
	if err := os.MkdirAll(outDir, 0o750); err != nil {
		return err
	}
	tmpFile, err := os.CreateTemp(outDir, "heap-*.pprof.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()
	defer func() {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
	}()

	if err := pprof.WriteHeapProfile(tmpFile); err != nil {
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}
	finalPath := filepath.Join(outDir, fmt.Sprintf("heap-%s.pprof", time.Now().UTC().Format("20060102T150405Z")))
	return os.Rename(tmpPath, finalPath)
}
