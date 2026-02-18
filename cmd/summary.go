package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/SisyphusSQ/summary-mysql/internal/collector"
	"github.com/SisyphusSQ/summary-mysql/internal/formatter"
	l "github.com/SisyphusSQ/summary-mysql/pkg/log"
)

var (
	summaryHost       string
	summaryPort       int
	summaryUser       string
	summaryPassword   string
	summaryDatabase   string
	summaryFormat     string
	summaryNoSnapshot bool
)

var summaryCmd = &cobra.Command{
	Use:   "summary",
	Short: "Get MySQL summary report",
	Long: `Get a comprehensive MySQL summary report including:
  - Version and basic info
  - Variables and status
  - Databases, plugins, and engines
  - Process list and user stats
  - Replication and binlog info
  - InnoDB status
  - QPS/TPS (with 10-second snapshot)`,
	Example: `  # Get summary with default settings
  summary-mysql summary

  # Connect to remote MySQL
  summary-mysql summary -t 192.168.1.100 -P 3306 -u root -p

  # Get text output instead of JSON
  summary-mysql summary --format text

  # Skip snapshot (faster, no QPS/TPS)
  summary-mysql summary --no-snapshot`,
	RunE: runSummary,
}

func init() {
	summaryCmd.Flags().StringVarP(&summaryHost, "host", "t", "localhost",
		"MySQL host")
	summaryCmd.Flags().IntVarP(&summaryPort, "port", "P", 3306,
		"MySQL port")
	summaryCmd.Flags().StringVarP(&summaryUser, "user", "u", "root",
		"MySQL user")
	summaryCmd.Flags().StringVarP(&summaryPassword, "password", "p", "",
		"MySQL password")
	summaryCmd.Flags().StringVar(&summaryDatabase, "database", "mysql",
		"MySQL database")
	summaryCmd.Flags().StringVar(&summaryFormat, "format", "text",
		"Output format: text or json")
	summaryCmd.Flags().BoolVar(&summaryNoSnapshot, "no-snapshot", false,
		"Skip 10-second snapshot for QPS/TPS calculation")

	rootCmd.AddCommand(summaryCmd)
}

func runSummary(cmd *cobra.Command, args []string) error {
	cfg := &collector.DBConfig{
		Host:     summaryHost,
		Port:     summaryPort,
		User:     summaryUser,
		Password: summaryPassword,
		Database: summaryDatabase,
		Timeout:  30 * time.Second,
	}

	l.Logger.Infof("connecting to MySQL at %s:%d", summaryHost, summaryPort)

	db, err := collector.NewDB(cfg)
	if err != nil {
		return fmt.Errorf("failed to connect to MySQL: %w", err)
	}
	defer db.Close()

	l.Logger.Infof("connected to MySQL successfully")

	collectCfg := collector.DefaultConfig()
	collectCfg.Snapshot = !summaryNoSnapshot

	mysqlCollector := collector.NewMySQLCollector(db, collectCfg)

	l.Logger.Infof("collecting MySQL information...")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	info, err := mysqlCollector.Collect(ctx)
	if err != nil {
		return fmt.Errorf("failed to collect MySQL info: %w", err)
	}

	fmter, err := formatter.NewFormatter(summaryFormat)
	if err != nil {
		return fmt.Errorf("invalid format: %w", err)
	}

	output, err := fmter.Format(info)
	if err != nil {
		return fmt.Errorf("failed to format output: %w", err)
	}

	fmt.Println(output)
	return nil
}

func initSummary() {
}
