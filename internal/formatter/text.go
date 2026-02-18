package formatter

import (
	"fmt"
	"strings"
	"time"

	"github.com/SisyphusSQ/summary-mysql/internal/collector"
)

func formatDuration(seconds uint64) string {
	d := time.Duration(seconds) * time.Second
	days := int(d.Hours() / 24)
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60
	secs := int(d.Seconds()) % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm %ds", days, hours, minutes, secs)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm %ds", hours, minutes, secs)
	}
	if minutes > 0 {
		return fmt.Sprintf("%dm %ds", minutes, secs)
	}
	return fmt.Sprintf("%ds", secs)
}

func formatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// TextFormatter 文本格式化器
type TextFormatter struct{}

func NewTextFormatter() *TextFormatter {
	return &TextFormatter{}
}

func (f *TextFormatter) Name() string {
	return "text"
}

func (f *TextFormatter) ContentType() string {
	return "text/plain"
}

func (f *TextFormatter) Format(info *collector.MySQLInfo) (string, error) {
	var sb strings.Builder

	// Header
	sb.WriteString("=" + strings.Repeat("=", 60) + "\n")
	sb.WriteString(fmt.Sprintf("MySQL Summary Report - %s\n", info.Timestamp.Format(time.RFC3339)))
	sb.WriteString("=" + strings.Repeat("=", 60) + "\n\n")

	// Version
	sb.WriteString(fmt.Sprintf("MySQL Version: %s\n", info.Version))
	if info.HostInfo != "" {
		sb.WriteString(fmt.Sprintf("Host: %s\n", info.HostInfo))
	}
	sb.WriteString("\n")

	// Run Stats (if available)
	if info.RunStats != nil {
		sb.WriteString("-" + strings.Repeat("-", 40) + "\n")
		sb.WriteString("Run Statistics (QPS/TPS calculated from 10s snapshot)\n")
		sb.WriteString("-" + strings.Repeat("-", 40) + "\n")
		sb.WriteString(fmt.Sprintf("Uptime: %s\n", formatDuration(info.RunStats.Uptime)))
		sb.WriteString(fmt.Sprintf("QPS: %.2f\n", info.RunStats.QPS))
		sb.WriteString(fmt.Sprintf("TPS: %.2f\n", info.RunStats.TPS))
		sb.WriteString(fmt.Sprintf("Questions: %d\n", info.RunStats.Questions))
		sb.WriteString(fmt.Sprintf("Slow Queries: %d\n", info.RunStats.SlowQueries))
		sb.WriteString(fmt.Sprintf("Com_select: %d\n", info.RunStats.ComSelect))
		sb.WriteString(fmt.Sprintf("Com_insert: %d\n", info.RunStats.ComInsert))
		sb.WriteString(fmt.Sprintf("Com_update: %d\n", info.RunStats.ComUpdate))
		sb.WriteString(fmt.Sprintf("Com_delete: %d\n", info.RunStats.ComDelete))
		sb.WriteString(fmt.Sprintf("Com_commit: %d\n", info.RunStats.ComCommit))
		sb.WriteString(fmt.Sprintf("Bytes received: %s\n", formatBytes(info.RunStats.BytesReceived)))
		sb.WriteString(fmt.Sprintf("Bytes sent: %s\n", formatBytes(info.RunStats.BytesSent)))
		sb.WriteString("\n")

		// Threads
		sb.WriteString("Threads:\n")
		sb.WriteString(fmt.Sprintf("  Running: %d\n", info.RunStats.ThreadsRunning))
		sb.WriteString(fmt.Sprintf("  Connected: %d\n", info.RunStats.ThreadsConnected))
		sb.WriteString(fmt.Sprintf("  Cached: %d\n", info.RunStats.ThreadsCached))
		sb.WriteString(fmt.Sprintf("  Created: %d\n", info.RunStats.ThreadsCreated))
		sb.WriteString("\n")

		// Aborted
		sb.WriteString("Aborted:\n")
		sb.WriteString(fmt.Sprintf("  Connects: %d\n", info.RunStats.AbortedConnects))
		sb.WriteString(fmt.Sprintf("  Clients: %d\n", info.RunStats.AbortedClients))
		sb.WriteString("\n")
	}

	// Databases
	if len(info.Databases) > 0 {
		sb.WriteString("-" + strings.Repeat("-", 40) + "\n")
		sb.WriteString("Databases\n")
		sb.WriteString("-" + strings.Repeat("-", 40) + "\n")
		for _, db := range info.Databases {
			sb.WriteString(fmt.Sprintf("  - %s\n", db))
		}
		sb.WriteString("\n")
	}

	// Plugins
	if len(info.Plugins) > 0 {
		sb.WriteString("-" + strings.Repeat("-", 40) + "\n")
		sb.WriteString("Plugins\n")
		sb.WriteString("-" + strings.Repeat("-", 40) + "\n")
		for _, p := range info.Plugins {
			sb.WriteString(fmt.Sprintf("  - %s (%s) - %s\n", p.Name, p.Type, p.Status))
		}
		sb.WriteString("\n")
	}

	// Engines
	if len(info.Engines) > 0 {
		sb.WriteString("-" + strings.Repeat("-", 40) + "\n")
		sb.WriteString("Storage Engines\n")
		sb.WriteString("-" + strings.Repeat("-", 40) + "\n")
		for _, e := range info.Engines {
			sb.WriteString(fmt.Sprintf("  - %s: %s (%s)\n", e.Name, e.Status, e.Support))
		}
		sb.WriteString("\n")
	}

	// Process List
	if len(info.ProcessList) > 0 {
		sb.WriteString("-" + strings.Repeat("-", 40) + "\n")
		sb.WriteString(fmt.Sprintf("Process List (%d threads)\n", len(info.ProcessList)))
		sb.WriteString("-" + strings.Repeat("-", 40) + "\n")
		sb.WriteString(fmt.Sprintf("%-8s %-15s %-10s %-8s %s\n", "ID", "User", "Command", "Time", "State"))
		sb.WriteString(fmt.Sprintf("%-8s %-15s %-10s %-8s %s\n", strings.Repeat("-", 8), strings.Repeat("-", 15), strings.Repeat("-", 10), strings.Repeat("-", 8), strings.Repeat("-", 20)))
		for i, p := range info.ProcessList {
			if i > 20 { // Limit to first 20
				sb.WriteString(fmt.Sprintf("  ... and %d more\n", len(info.ProcessList)-20))
				break
			}
			state := p.State
			if len(state) > 20 {
				state = state[:20]
			}
			sb.WriteString(fmt.Sprintf("%-8d %-15s %-10s %-8d %s\n", p.ID, p.User, p.Command, p.Time, state))
		}
		sb.WriteString("\n")
	}

	// Replication
	if info.Replication != nil {
		sb.WriteString("-" + strings.Repeat("-", 40) + "\n")
		sb.WriteString("Replication Status\n")
		sb.WriteString("-" + strings.Repeat("-", 40) + "\n")
		if info.Replication.IsMaster {
			sb.WriteString("Role: MASTER\n")
			sb.WriteString(fmt.Sprintf("Binlog File: %s\n", info.Replication.MasterLogFile))
			sb.WriteString(fmt.Sprintf("Binlog Position: %d\n", info.Replication.ReadMasterLogPos))
		}
		if info.Replication.IsSlave {
			sb.WriteString("Role: SLAVE\n")
			sb.WriteString(fmt.Sprintf("Master Host: %s\n", info.Replication.MasterHost))
			sb.WriteString(fmt.Sprintf("Master User: %s\n", info.Replication.MasterUser))
			sb.WriteString(fmt.Sprintf("IO Running: %v\n", info.Replication.SlaveIORunning))
			sb.WriteString(fmt.Sprintf("SQL Running: %v\n", info.Replication.SlaveSQLRunning))
			if info.Replication.SecondsBehindMaster != nil {
				sb.WriteString(fmt.Sprintf("Seconds Behind Master: %d\n", *info.Replication.SecondsBehindMaster))
			}
		}
		if info.Replication.GTIDMode != "" {
			sb.WriteString(fmt.Sprintf("GTID Mode: %s\n", info.Replication.GTIDMode))
			sb.WriteString(fmt.Sprintf("GTID Executed: %s\n", info.Replication.GTIDExecuted))
		}
		sb.WriteString("\n")
	}

	// Binlog
	if info.Binlog != nil {
		sb.WriteString("-" + strings.Repeat("-", 40) + "\n")
		sb.WriteString("Binary Logging\n")
		sb.WriteString("-" + strings.Repeat("-", 40) + "\n")
		sb.WriteString(fmt.Sprintf("Format: %s\n", info.Binlog.BinlogFormat))
		sb.WriteString(fmt.Sprintf("Max Size: %s\n", formatBytes(info.Binlog.MaxBinlogSize)))
		sb.WriteString(fmt.Sprintf("Sync Binlog: %d\n", info.Binlog.SyncBinlog))
		if len(info.Binlog.BinlogFiles) > 0 {
			sb.WriteString("Binlog Files:\n")
			for _, f := range info.Binlog.BinlogFiles {
				sb.WriteString(fmt.Sprintf("  - %s (%s)\n", f.FileName, formatBytes(f.FileSize)))
			}
		}
		sb.WriteString("\n")
	}

	// InnoDB
	if info.InnoDB != nil {
		sb.WriteString("-" + strings.Repeat("-", 40) + "\n")
		sb.WriteString("InnoDB Status\n")
		sb.WriteString("-" + strings.Repeat("-", 40) + "\n")
		if info.InnoDB.Metrics != nil {
			m := info.InnoDB.Metrics
			sb.WriteString(fmt.Sprintf("Rows Inserted: %d\n", m.RowsInserted))
			sb.WriteString(fmt.Sprintf("Rows Updated: %d\n", m.RowsUpdated))
			sb.WriteString(fmt.Sprintf("Rows Deleted: %d\n", m.RowsDeleted))
			sb.WriteString(fmt.Sprintf("Rows Read: %d\n", m.RowsRead))
			sb.WriteString(fmt.Sprintf("Lock Waits: %d\n", m.LockWaits))
		}
		sb.WriteString("\n")
	}

	// Key Variables
	if info.Variables != nil {
		sb.WriteString("-" + strings.Repeat("-", 40) + "\n")
		sb.WriteString("Key Variables\n")
		sb.WriteString("-" + strings.Repeat("-", 40) + "\n")
		keyVars := []string{
			"datadir",
			"socket",
			"port",
			"max_connections",
			"character_set_server",
			"collation_server",
			"default_storage_engine",
			"log_bin",
			"server_id",
			"read_only",
		}
		for _, key := range keyVars {
			if val, ok := info.Variables[key]; ok {
				sb.WriteString(fmt.Sprintf("  %s: %s\n", key, val))
			}
		}
		sb.WriteString("\n")
	}

	sb.WriteString("=" + strings.Repeat("=", 60) + "\n")
	sb.WriteString("End of Report\n")
	sb.WriteString("=" + strings.Repeat("=", 60) + "\n")

	return sb.String(), nil
}
