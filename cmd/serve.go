package cmd

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/manifest-network/manifest-cloud-api/internal/api"
	"github.com/manifest-network/manifest-cloud-api/internal/db"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the REST API server",
	Run: func(cmd *cobra.Command, args []string) {
		dbURL := viper.GetString("database_url")
		if dbURL == "" {
			log.Fatal("DATABASE_URL must be set via env or config")
		}

		pool := db.NewPool(dbURL)
		defer pool.Close()

		handler := &api.Handler{DB: pool}

		r := chi.NewRouter()
		r.Route("/api/v1", func(r chi.Router) {
			r.Get("/databases", handler.ListDatabases)
		})

		addr := viper.GetString("listen_addr")
		if addr == "" {
			addr = ":8080"
		}
		log.Println("Starting server on", addr)
		log.Fatal(http.ListenAndServe(addr, r))
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)

	serveCmd.Flags().String("database_url", "", "PostgreSQL connection URL")
	serveCmd.Flags().String("listen_addr", ":8080", "Server address")
	viper.BindPFlag("database_url", serveCmd.Flags().Lookup("database_url"))
	viper.BindPFlag("listen_addr", serveCmd.Flags().Lookup("listen_addr"))
}
