// Command boutique runs the Boutique Taraneh shop.
//
//	boutique                         start the web server (runs migrations first)
//	boutique migrate                 only apply database migrations
//	boutique create-admin -phone 09… -password …   create or promote an admin
//	boutique import-instagram -dir ./export [-dry-run]
//	boutique seed [-dir ./seed]       load the starter products and photos
//	boutique seed-upload [-dir ./seed] put seed/media/* in the bucket (run from your machine)
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/arshamalh/boutique-taraneh/internal/auth"
	"github.com/arshamalh/boutique-taraneh/internal/config"
	"github.com/arshamalh/boutique-taraneh/internal/db"
	"github.com/arshamalh/boutique-taraneh/internal/httpapi"
	"github.com/arshamalh/boutique-taraneh/internal/igimport"
	"github.com/arshamalh/boutique-taraneh/internal/media"
	"github.com/arshamalh/boutique-taraneh/internal/objstore"
	"github.com/arshamalh/boutique-taraneh/internal/seed"
	"github.com/arshamalh/boutique-taraneh/internal/store"
	"github.com/arshamalh/boutique-taraneh/web"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cmd := "serve"
	args := os.Args[1:]
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}

	var err error
	switch cmd {
	case "serve":
		err = serve(ctx, log)
	case "migrate":
		err = withStore(ctx, func(*store.Store) error { return nil })
	case "create-admin":
		err = createAdmin(ctx, args)
	case "import-instagram":
		err = importInstagram(ctx, log, args)
	case "seed":
		err = runSeed(ctx, log, args)
	case "seed-upload":
		err = seedUpload(ctx, log, args)
	default:
		err = fmt.Errorf("unknown command %q (serve | migrate | create-admin | import-instagram | seed | seed-upload)", cmd)
	}
	if err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func withStore(ctx context.Context, fn func(*store.Store) error) error {
	cfg := config.Load()
	conn, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := db.Migrate(ctx, conn); err != nil {
		return err
	}
	return fn(store.New(conn))
}

func openObjects(log *slog.Logger) (objstore.Store, error) {
	oc := objstore.FromEnv(config.Load().MediaDir)
	objects, err := objstore.Open(oc)
	if err == nil {
		log.Info("media storage", "where", oc.Describe())
	}
	return objects, err
}

func serve(ctx context.Context, log *slog.Logger) error {
	cfg := config.Load()
	objects, err := openObjects(log)
	if err != nil {
		return err
	}
	spa, err := web.Files()
	if err != nil {
		return err
	}
	return withStore(ctx, func(st *store.Store) error {
		api := httpapi.New(st, objects, media.NewProcessor(objects, log), cfg, log, spa)
		srv := &http.Server{
			Addr:              cfg.Addr,
			Handler:           api.Handler(),
			ReadHeaderTimeout: 10 * time.Second,
			IdleTimeout:       120 * time.Second,
		}

		go func() { // tidy expired sessions daily
			t := time.NewTicker(24 * time.Hour)
			defer t.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-t.C:
					if err := st.PurgeExpiredSessions(ctx); err != nil {
						log.Warn("purge sessions", "err", err)
					}
				}
			}
		}()

		errCh := make(chan error, 1)
		go func() {
			log.Info("listening", "addr", cfg.Addr)
			errCh <- srv.ListenAndServe()
		}()
		select {
		case err := <-errCh:
			if errors.Is(err, http.ErrServerClosed) {
				return nil
			}
			return err
		case <-ctx.Done():
			shutCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			return srv.Shutdown(shutCtx)
		}
	})
}

func createAdmin(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("create-admin", flag.ExitOnError)
	phone := fs.String("phone", "", "mobile number, e.g. 09123456789")
	name := fs.String("name", "", "display name")
	password := fs.String("password", os.Getenv("ADMIN_PASSWORD"), "password (or ADMIN_PASSWORD env)")
	fs.Parse(args) //nolint:errcheck

	p, err := auth.NormalizePhone(*phone)
	if err != nil {
		return err
	}
	if len(*password) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	hash, err := auth.HashPassword(*password)
	if err != nil {
		return err
	}
	return withStore(ctx, func(st *store.Store) error {
		if err := st.PromoteOrCreateAdmin(ctx, p, *name, hash); err != nil {
			return err
		}
		fmt.Println("admin ready:", p)
		return nil
	})
}

func importInstagram(ctx context.Context, log *slog.Logger, args []string) error {
	fs := flag.NewFlagSet("import-instagram", flag.ExitOnError)
	dir := fs.String("dir", "", "unzipped Instagram export folder")
	dry := fs.Bool("dry-run", false, "only list what would be imported")
	fs.Parse(args) //nolint:errcheck
	if *dir == "" {
		return errors.New("-dir is required")
	}
	objects, err := openObjects(log)
	if err != nil {
		return err
	}
	return withStore(ctx, func(st *store.Store) error {
		res, err := igimport.Run(ctx, st, igimport.Options{ExportDir: *dir, Media: media.NewProcessor(objects, log), DryRun: *dry}, log)
		fmt.Printf("posts found: %d, imported: %d, already there: %d, files copied: %d\n",
			res.Posts, res.Created, res.Skipped, res.Files)
		return err
	})
}

func runSeed(ctx context.Context, log *slog.Logger, args []string) error {
	fs := flag.NewFlagSet("seed", flag.ExitOnError)
	dir := fs.String("dir", "./seed", "folder with products.json and media/")
	fs.Parse(args) //nolint:errcheck
	objects, err := openObjects(log)
	if err != nil {
		return err
	}
	return withStore(ctx, func(st *store.Store) error {
		n, err := seed.Run(ctx, st, objects, *dir, log)
		fmt.Printf("seeded %d new products\n", n)
		return err
	})
}

func seedUpload(ctx context.Context, log *slog.Logger, args []string) error {
	fs := flag.NewFlagSet("seed-upload", flag.ExitOnError)
	dir := fs.String("dir", "./seed", "folder with products.json and media/")
	fs.Parse(args) //nolint:errcheck
	objects, err := openObjects(log)
	if err != nil {
		return err
	}
	n, err := seed.Upload(ctx, objects, *dir, log)
	fmt.Printf("uploaded %d files (others were already there)\n", n)
	return err
}
