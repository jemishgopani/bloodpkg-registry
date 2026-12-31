package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bloodpkg/bloodpkg/services/api/internal/config"
	"github.com/bloodpkg/bloodpkg/services/api/internal/db"
	"github.com/bloodpkg/bloodpkg/services/api/internal/httpapi"
	"github.com/bloodpkg/bloodpkg/services/api/internal/jobs"
	"github.com/bloodpkg/bloodpkg/services/api/internal/mailer"
	"github.com/bloodpkg/bloodpkg/services/api/internal/parser"
	"github.com/bloodpkg/bloodpkg/services/api/internal/source"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	args := os.Args[2:]
	cfg := config.Load()

	switch cmd {
	case "parse-file":
		if len(args) != 1 {
			fmt.Fprintln(os.Stderr, "usage: bloodpkg parse-file <path/to/package.blood>")
			os.Exit(2)
		}
		b, err := os.ReadFile(args[0])
		if err != nil {
			fatal(logger, "read file failed", err)
		}
		out := parser.ParsePackage(string(b))
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(out)
	case "migrate":
		pool := mustPool(cfg)
		defer pool.Close()
		if err := db.Migrate(context.Background(), pool); err != nil {
			fatal(logger, "migrate failed", err)
		}
		logger.Info("migrations applied")
	case "seed":
		fs := flag.NewFlagSet("seed", flag.ExitOnError)
		bloodLimit := fs.Int("blood-limit", 25, "max manifests to index from anomalyco/blood")
		includeAwesome := fs.Bool("awesome", false, "enqueue awesome-blood repos")
		_ = fs.Parse(args)
		pool := mustPool(cfg)
		defer pool.Close()
		if err := db.Migrate(context.Background(), pool); err != nil {
			fatal(logger, "migrate failed", err)
		}
		st := db.NewPostgresStore(pool)
		prov := source.NewGitHubProvider(cfg.GitHubAPIBase, cfg.GitHubToken)
		runner := jobs.NewRunner(st, prov, logger, "seed-cli")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		n, err := runner.SyncRepo(ctx, "anomalyco", "blood", "", "", "official_seed", *bloodLimit)
		if err != nil {
			fatal(logger, "seed anomalyco/blood failed", err)
		}
		logger.Info("seeded anomalyco/blood", "packages_indexed", n)
		if *includeAwesome {
			if err := st.EnqueueJob(ctx, "seed_awesome", map[string]string{}, "seed:awesome", time.Now().UTC()); err != nil {
				fatal(logger, "enqueue awesome failed", err)
			}
			runner.DrainOnce(ctx, 1)
			logger.Info("enqueued awesome-blood repositories for worker sync")
		}
	case "sync":
		fs := flag.NewFlagSet("sync", flag.ExitOnError)
		limit := fs.Int("limit", cfg.SyncBatchSize, "max packages to check")
		coord := fs.String("coordinate", "", "single canonical coordinate to sync (e.g. github:owner/repo or github:owner/repo//subpath)")
		force := fs.Bool("force", false, "force manifest re-fetch even if commit SHA is unchanged")
		_ = fs.Parse(args)
		pool := mustPool(cfg)
		defer pool.Close()
		if err := db.Migrate(context.Background(), pool); err != nil {
			fatal(logger, "migrate failed", err)
		}
		st := db.NewPostgresStore(pool)
		prov := source.NewGitHubProvider(cfg.GitHubAPIBase, cfg.GitHubToken)
		runner := jobs.NewRunner(st, prov, logger, "sync-cli")
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		defer cancel()
		rep, err := runner.SyncBatch(ctx, jobs.SyncOptions{
			Limit:      *limit,
			Coordinate: *coord,
			Force:      *force,
			Interval:   cfg.SyncInterval,
		})
		if err != nil {
			fatal(logger, "sync failed", err)
		}
		logger.Info("sync complete",
			"checked", rep.Checked,
			"updated", rep.Updated,
			"unchanged", rep.Unchanged,
			"missing", rep.Missing,
			"errors", rep.Errors,
			"rate_limited", rep.RateLimited,
		)
	case "crawl":
		pool := mustPool(cfg)
		defer pool.Close()
		st := db.NewPostgresStore(pool)
		prov := source.NewGitHubProvider(cfg.GitHubAPIBase, cfg.GitHubToken)
		runner := jobs.NewRunner(st, prov, logger, "crawl-cli")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		targets, err := st.ListDueSyncCoords(ctx, 20)
		if err != nil {
			fatal(logger, "list due syncs failed", err)
		}
		for _, t := range targets {
			n, err := runner.SyncRepo(ctx, t.Owner, t.Repo, t.Subpath, t.ETag, "scheduled_sync", 50)
			if err != nil {
				logger.Warn("sync failed", "target", t.Owner+"/"+t.Repo, "err", err)
				continue
			}
			logger.Info("synced", "target", t.Owner+"/"+t.Repo, "subpath", t.Subpath, "indexed", n)
		}
		runner.DrainOnce(ctx, 20)
	case "reparse":
		pool := mustPool(cfg)
		defer pool.Close()
		st := db.NewPostgresStore(pool)
		n, err := st.ReparseAll(context.Background(), time.Now().UTC())
		if err != nil {
			fatal(logger, "reparse failed", err)
		}
		logger.Info("reparsed stored manifests", "versions_updated", n)
	case "serve":
		pool := mustPool(cfg)
		defer pool.Close()
		if err := db.Migrate(context.Background(), pool); err != nil {
			fatal(logger, "migrate failed", err)
		}
		st := db.NewPostgresStore(pool)
		prov := source.NewGitHubProvider(cfg.GitHubAPIBase, cfg.GitHubToken)
		mailClient := mailer.NewResendMailer(cfg.ResendAPIKey, cfg.ResendFrom)
		logger.Info("mailer configured", "enabled", mailClient.Enabled(), "from", cfg.ResendFrom)
		handler := httpapi.New(st, cfg, logger, mailClient)

		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()
		if cfg.WorkerEnabled {
			runner := jobs.NewRunner(st, prov, logger, "api-embedded").WithMailer(mailClient, cfg.PublicBaseURL)
			go runner.Start(ctx, cfg.WorkerPollEvery)
			if cfg.SyncEnabled {
				go runner.StartAutoSync(ctx, cfg.SyncPollEvery, cfg.SyncBatchSize, cfg.SyncInterval)
			}
		}

		srv := &http.Server{
			Addr:              fmt.Sprintf(":%d", cfg.Port),
			Handler:           handler,
			ReadHeaderTimeout: 10 * time.Second,
			ReadTimeout:       15 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
		}
		go func() {
			logger.Info("bloodpkg api listening", "addr", srv.Addr, "worker_enabled", cfg.WorkerEnabled)
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				fatal(logger, "server error", err)
			}
		}()
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
		logger.Info("shutdown complete")
	default:
		usage()
		os.Exit(2)
	}
}

func mustPool(cfg config.Config) *pgxpool.Pool {
	if cfg.DatabaseURL == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL is required")
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect db: %v\n", err)
		os.Exit(1)
	}
	if err := pool.Ping(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "ping db: %v\n", err)
		os.Exit(1)
	}
	return pool
}

func fatal(logger *slog.Logger, msg string, err error) {
	logger.Error(msg, "err", err)
	os.Exit(1)
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: bloodpkg <serve|migrate|seed|sync|crawl|reparse|parse-file>")
}
