package handler

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/SisyphusSQ/summary-mysql/internal/collector"
	"github.com/SisyphusSQ/summary-mysql/internal/formatter"
)

type MySQLCollectorService struct{}

func NewMySQLCollectorService() *MySQLCollectorService {
	return &MySQLCollectorService{}
}

func sanitizeError(err error) string {
	if err == nil {
		return "unknown error"
	}
	msg := err.Error()
	if strings.Contains(msg, "connection refused") {
		return "MySQL connection refused"
	}
	if strings.Contains(msg, "timeout") {
		return "MySQL connection timeout"
	}
	if strings.Contains(msg, "access denied") {
		return "MySQL authentication failed"
	}
	if strings.Contains(msg, "unknown database") {
		return "MySQL database not found"
	}
	return "MySQL error"
}

func InitMySQLTools(s *server.MCPServer, svc *MySQLCollectorService) {
	summaryTool := mcp.NewTool(
		"mysql_summary",
		mcp.WithDescription("Get MySQL summary including variables, status, databases, plugins, engines, process list, users, replication, binlog, and InnoDB status. Performs 10-second snapshot for QPS/TPS calculation."),
		mcp.WithString("host",
			mcp.DefaultString("localhost"),
			mcp.Description("MySQL host"),
		),
		mcp.WithNumber("port",
			mcp.DefaultNumber(3306),
			mcp.Description("MySQL port"),
		),
		mcp.WithString("user",
			mcp.DefaultString("root"),
			mcp.Description("MySQL user"),
		),
		mcp.WithString("password",
			mcp.Description("MySQL password"),
		),
		mcp.WithString("database",
			mcp.DefaultString("mysql"),
			mcp.Description("MySQL database"),
		),
		mcp.WithString("format",
			mcp.DefaultString("json"),
			mcp.Description("Output format: json or text"),
		),
	)

	s.AddTool(summaryTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.GetArguments()

		host := getStringArg(args, "host", "localhost")
		port := int(getFloat64Arg(args, "port", 3306))
		user := getStringArg(args, "user", "root")
		password := getStringArg(args, "password", "")
		database := getStringArg(args, "database", "mysql")
		format := getStringArg(args, "format", "json")
		snapshot := getBoolArg(args, "snapshot", true)

		if host == "" {
			host = "localhost"
		}
		if port < 1 || port > 65535 {
			return mcp.NewToolResultError("Invalid port number"), nil
		}
		if user == "" {
			user = "root"
		}
		if database == "" {
			database = "mysql"
		}
		if format != "json" && format != "text" {
			return mcp.NewToolResultError("Invalid format, use 'json' or 'text'"), nil
		}

		cfg := &collector.DBConfig{
			Host:     host,
			Port:     port,
			User:     user,
			Password: password,
			Database: database,
			Timeout:  30 * time.Second,
		}

		db, err := collector.NewDB(cfg)
		if err != nil {
			return mcp.NewToolResultError(sanitizeError(err)), nil
		}
		defer db.Close()

		collectCfg := collector.DefaultConfig()
		collectCfg.Snapshot = snapshot

		mysqlCollector := collector.NewMySQLCollector(db, collectCfg)

		collectCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()

		info, err := mysqlCollector.Collect(collectCtx)
		if err != nil {
			return mcp.NewToolResultError(sanitizeError(err)), nil
		}

		fmter, err := formatter.NewFormatter(format)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Invalid format: %v", err)), nil
		}

		output, err := fmter.Format(info)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to format output: %v", err)), nil
		}

		return mcp.NewToolResultText(output), nil
	})

	statusTool := mcp.NewTool(
		"mysql_status",
		mcp.WithDescription("Get quick MySQL status including uptime, threads, queries, and connections"),
		mcp.WithString("host",
			mcp.DefaultString("localhost"),
			mcp.Description("MySQL host"),
		),
		mcp.WithNumber("port",
			mcp.DefaultNumber(3306),
			mcp.Description("MySQL port"),
		),
		mcp.WithString("user",
			mcp.DefaultString("root"),
			mcp.Description("MySQL user"),
		),
		mcp.WithString("password",
			mcp.Description("MySQL password"),
		),
	)

	s.AddTool(statusTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.GetArguments()

		host := getStringArg(args, "host", "localhost")
		port := int(getFloat64Arg(args, "port", 3306))
		user := getStringArg(args, "user", "root")
		password := getStringArg(args, "password", "")

		cfg := &collector.DBConfig{
			Host:     host,
			Port:     port,
			User:     user,
			Password: password,
			Database: "mysql",
			Timeout:  30 * time.Second,
		}

		db, err := collector.NewDB(cfg)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to connect to MySQL: %v", err)), nil
		}
		defer db.Close()

		status, err := db.ShowStatus(ctx)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to get status: %v", err)), nil
		}

		output := "MySQL Status:\n"
		output += fmt.Sprintf("Uptime: %s\n", status["Uptime"])
		output += fmt.Sprintf("Threads: %s\n", status["Threads_connected"])
		output += fmt.Sprintf("Questions: %s\n", status["Questions"])
		output += fmt.Sprintf("Slow queries: %s\n", status["Slow_queries"])
		output += fmt.Sprintf("Connections: %s\n", status["Connections"])
		output += fmt.Sprintf("Aborted connects: %s\n", status["Aborted_connects"])

		return mcp.NewToolResultText(output), nil
	})

	variablesTool := mcp.NewTool(
		"mysql_variables",
		mcp.WithDescription("Get MySQL system variables"),
		mcp.WithString("host",
			mcp.DefaultString("localhost"),
			mcp.Description("MySQL host"),
		),
		mcp.WithNumber("port",
			mcp.DefaultNumber(3306),
			mcp.Description("MySQL port"),
		),
		mcp.WithString("user",
			mcp.DefaultString("root"),
			mcp.Description("MySQL user"),
		),
		mcp.WithString("password",
			mcp.Description("MySQL password"),
		),
		mcp.WithString("pattern",
			mcp.Description("Variable name pattern to filter (e.g., 'max_%')"),
		),
	)

	s.AddTool(variablesTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.GetArguments()

		host := getStringArg(args, "host", "localhost")
		port := int(getFloat64Arg(args, "port", 3306))
		user := getStringArg(args, "user", "root")
		password := getStringArg(args, "password", "")
		pattern := getStringArg(args, "pattern", "")

		cfg := &collector.DBConfig{
			Host:     host,
			Port:     port,
			User:     user,
			Password: password,
			Database: "mysql",
			Timeout:  30 * time.Second,
		}

		db, err := collector.NewDB(cfg)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to connect to MySQL: %v", err)), nil
		}
		defer db.Close()

		vars, err := db.ShowVariables(ctx)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to get variables: %v", err)), nil
		}

		output := "MySQL Variables:\n"
		for k, v := range vars {
			if pattern == "" || matchesPattern(k, pattern) {
				output += fmt.Sprintf("  %s: %s\n", k, v)
			}
		}

		return mcp.NewToolResultText(output), nil
	})

	processListTool := mcp.NewTool(
		"mysql_processlist",
		mcp.WithDescription("Get MySQL process list"),
		mcp.WithString("host",
			mcp.DefaultString("localhost"),
			mcp.Description("MySQL host"),
		),
		mcp.WithNumber("port",
			mcp.DefaultNumber(3306),
			mcp.Description("MySQL port"),
		),
		mcp.WithString("user",
			mcp.DefaultString("root"),
			mcp.Description("MySQL user"),
		),
		mcp.WithString("password",
			mcp.Description("MySQL password"),
		),
	)

	s.AddTool(processListTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.GetArguments()

		host := getStringArg(args, "host", "localhost")
		port := int(getFloat64Arg(args, "port", 3306))
		user := getStringArg(args, "user", "root")
		password := getStringArg(args, "password", "")

		cfg := &collector.DBConfig{
			Host:     host,
			Port:     port,
			User:     user,
			Password: password,
			Database: "mysql",
			Timeout:  30 * time.Second,
		}

		db, err := collector.NewDB(cfg)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to connect to MySQL: %v", err)), nil
		}
		defer db.Close()

		processes, err := db.ShowProcessList(ctx)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to get process list: %v", err)), nil
		}

		output := fmt.Sprintf("MySQL Process List (%d threads):\n", len(processes))
		output += fmt.Sprintf("%-8s %-15s %-10s %-8s %s\n", "ID", "User", "Command", "Time", "State")
		output += fmt.Sprintf("%-8s %-15s %-10s %-8s %s\n", "--------", "---------------", "----------", "--------", "--------------------")

		for _, p := range processes {
			state := p.State
			if len(state) > 20 {
				state = state[:20]
			}
			output += fmt.Sprintf("%-8d %-15s %-10s %-8d %s\n", p.ID, p.User, p.Command, p.Time, state)
		}

		return mcp.NewToolResultText(output), nil
	})
}

func getStringArg(args map[string]interface{}, key, defaultValue string) string {
	if v, ok := args[key].(string); ok {
		return v
	}
	return defaultValue
}

func getFloat64Arg(args map[string]interface{}, key string, defaultValue float64) float64 {
	if v, ok := args[key].(float64); ok {
		return v
	}
	return defaultValue
}

func getBoolArg(args map[string]interface{}, key string, defaultValue bool) bool {
	if v, ok := args[key].(bool); ok {
		return v
	}
	return defaultValue
}

func matchesPattern(s, pattern string) bool {
	if pattern == "" {
		return true
	}
	// Simple wildcard matching
	if len(pattern) > 0 && pattern[len(pattern)-1] == '%' {
		prefix := pattern[:len(pattern)-1]
		return len(s) >= len(prefix) && s[:len(prefix)] == prefix
	}
	return s == pattern
}
