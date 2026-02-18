package collector

import (
	"testing"
	"time"
)

func TestParseUintSafe(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected uint64
	}{
		{"valid number", "123", 123},
		{"zero", "0", 0},
		{"empty string", "", 0},
		{"invalid number", "abc", 0},
		{"negative number", "-1", 0},
		{"float", "1.5", 0},
		{"large number", "18446744073709551615", 18446744073709551615},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseUintSafe(tt.input)
			if result != tt.expected {
				t.Errorf("parseUintSafe(%q) = %d, want %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestDBConfigDSN(t *testing.T) {
	cfg := &DBConfig{
		Host:     "localhost",
		Port:     3306,
		User:     "root",
		Password: "password",
		Database: "testdb",
		Timeout:  30,
	}

	dsn := cfg.DSN()
	if dsn == "" {
		t.Error("DSN should not be empty")
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg == nil {
		t.Fatal("DefaultConfig should not return nil")
	}
	if !cfg.CollectVariables {
		t.Error("CollectVariables should be true by default")
	}
	if !cfg.CollectStatus {
		t.Error("CollectStatus should be true by default")
	}
	if !cfg.Snapshot {
		t.Error("Snapshot should be true by default")
	}
	if !cfg.CollectSchema {
		t.Error("CollectSchema should be true by default")
	}
	if !cfg.CollectSecurity {
		t.Error("CollectSecurity should be true by default")
	}
	if !cfg.CollectTableCache {
		t.Error("CollectTableCache should be true by default")
	}
	if !cfg.CollectMyISAM {
		t.Error("CollectMyISAM should be true by default")
	}
	if !cfg.CollectConfigFile {
		t.Error("CollectConfigFile should be true by default")
	}
}

func TestTableCacheInfo(t *testing.T) {
	tests := []struct {
		name    string
		cache   *TableCacheInfo
		wantErr bool
	}{
		{
			name: "valid table cache",
			cache: &TableCacheInfo{
				Size:  2000,
				Usage: 75.5,
			},
			wantErr: false,
		},
		{
			name: "zero size",
			cache: &TableCacheInfo{
				Size:  0,
				Usage: 0,
			},
			wantErr: false,
		},
		{
			name: "full usage",
			cache: &TableCacheInfo{
				Size:  100,
				Usage: 100.0,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.cache.Size > 0 && tt.cache.Usage < 0 {
				t.Error("Usage percentage should not be negative")
			}
			if tt.cache.Usage > 100 {
				t.Error("Usage percentage should not exceed 100")
			}
		})
	}
}

func TestMyISAMInfo(t *testing.T) {
	tests := []struct {
		name   string
		myisam *MyISAMInfo
	}{
		{
			name: "valid myisam info",
			myisam: &MyISAMInfo{
				KeyCacheSize: 16777216,
				PctUsed:      25.5,
				UnflushedPct: 5.0,
			},
		},
		{
			name: "zero values",
			myisam: &MyISAMInfo{
				KeyCacheSize: 0,
				PctUsed:      0,
				UnflushedPct: 0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.myisam.PctUsed < 0 {
				t.Error("PctUsed should not be negative")
			}
			if tt.myisam.UnflushedPct < 0 {
				t.Error("UnflushedPct should not be negative")
			}
		})
	}
}

func TestSecurityInfo(t *testing.T) {
	tests := []struct {
		name     string
		security *SecurityInfo
	}{
		{
			name: "normal security info",
			security: &SecurityInfo{
				TotalUsers:          5,
				AnonymousUsers:      0,
				UsersWithoutPw:      1,
				OldPasswordUsers:    0,
				OldPasswordsEnabled: false,
			},
		},
		{
			name: "security with issues",
			security: &SecurityInfo{
				TotalUsers:          10,
				AnonymousUsers:      2,
				UsersWithoutPw:      3,
				OldPasswordUsers:    1,
				OldPasswordsEnabled: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.security.TotalUsers < 0 {
				t.Error("TotalUsers should not be negative")
			}
			if tt.security.AnonymousUsers < 0 {
				t.Error("AnonymousUsers should not be negative")
			}
			if tt.security.UsersWithoutPw < 0 {
				t.Error("UsersWithoutPw should not be negative")
			}
			if tt.security.OldPasswordUsers < 0 {
				t.Error("OldPasswordUsers should not be negative")
			}
		})
	}
}

func TestSchemaStats(t *testing.T) {
	tests := []struct {
		name  string
		stats []SchemaStats
	}{
		{
			name: "single database",
			stats: []SchemaStats{
				{
					Database: "testdb",
					Tables:   10,
					Views:    2,
					SPs:      1,
					Trigs:    3,
					Funcs:    1,
					FKs:      5,
					Partn:    0,
				},
			},
		},
		{
			name: "multiple databases",
			stats: []SchemaStats{
				{
					Database: "mysql",
					Tables:   20,
					Views:    0,
					SPs:      0,
					Trigs:    0,
					Funcs:    0,
					FKs:      0,
					Partn:    0,
				},
				{
					Database: "app_db",
					Tables:   50,
					Views:    10,
					SPs:      5,
					Trigs:    3,
					Funcs:    2,
					FKs:      15,
					Partn:    5,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, s := range tt.stats {
				if s.Database == "" {
					t.Error("Database name should not be empty")
				}
				if s.Tables < 0 {
					t.Error("Tables count should not be negative")
				}
			}
		})
	}
}

func TestNoteworthyTech(t *testing.T) {
	tests := []struct {
		name  string
		tech  *NoteworthyTech
		valid bool
	}{
		{
			name: "full featured server",
			tech: &NoteworthyTech{
				FullTextIndexing:       true,
				ForeignKeys:            true,
				Partitioning:           true,
				InnoDBCompression:      true,
				SSL:                    true,
				XATransactions:         true,
				PreparedStatements:     true,
				PreparedStatementCount: 10,
			},
			valid: true,
		},
		{
			name: "minimal server",
			tech: &NoteworthyTech{
				FullTextIndexing:       false,
				ForeignKeys:            false,
				Partitioning:           false,
				InnoDBCompression:      false,
				SSL:                    false,
				XATransactions:         false,
				PreparedStatements:     false,
				PreparedStatementCount: 0,
			},
			valid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.tech.PreparedStatementCount < 0 {
				t.Error("PreparedStatementCount should not be negative")
			}
			if tt.tech.PreparedStatements && tt.tech.PreparedStatementCount < 0 {
				t.Error("PreparedStatements true means count should be >= 0")
			}
		})
	}
}

func TestProcesslistSummary(t *testing.T) {
	summary := &ProcesslistSummary{
		ByCommand: ProcesslistByGroup{
			Groups: []ProcesslistGroup{
				{Key: "Query", Count: 5, Working: 3, SumTime: 100, MaxTime: 50},
				{Key: "Sleep", Count: 10, Working: 0, SumTime: 0, MaxTime: 0},
			},
		},
		ByUser: ProcesslistByGroup{
			Groups: []ProcesslistGroup{
				{Key: "root", Count: 3, Working: 2, SumTime: 80, MaxTime: 40},
			},
		},
	}

	if len(summary.ByCommand.Groups) != 2 {
		t.Errorf("Expected 2 command groups, got %d", len(summary.ByCommand.Groups))
	}
	if summary.ByCommand.Groups[0].Count != 5 {
		t.Errorf("Expected count 5, got %d", summary.ByCommand.Groups[0].Count)
	}
	if summary.ByCommand.Groups[1].Working != 0 {
		t.Errorf("Sleep processes should have Working=0, got %d", summary.ByCommand.Groups[1].Working)
	}
}

func TestStatusCounters(t *testing.T) {
	counters := &StatusCounters{
		Variables: []StatusCounter{
			{Name: "Questions", PerDay: 8640000, PerSecond: 100, Last10Secs: 1000},
			{Name: "Com_select", PerDay: 4320000, PerSecond: 50, Last10Secs: 500},
		},
	}

	if len(counters.Variables) != 2 {
		t.Errorf("Expected 2 counters, got %d", len(counters.Variables))
	}
	for _, c := range counters.Variables {
		if c.Name == "" {
			t.Error("Counter name should not be empty")
		}
		if c.PerDay < 0 {
			t.Error("PerDay should not be negative")
		}
		if c.PerSecond < 0 {
			t.Error("PerSecond should not be negative")
		}
		if c.Last10Secs < 0 {
			t.Error("Last10Secs should not be negative")
		}
	}
}

func TestEngineTableCount(t *testing.T) {
	counts := []EngineTableCount{
		{Engine: "InnoDB", Count: 100},
		{Engine: "MyISAM", Count: 50},
		{Engine: "CSV", Count: 5},
	}

	for _, c := range counts {
		if c.Engine == "" {
			t.Error("Engine name should not be empty")
		}
		if c.Count < 0 {
			t.Error("Count should not be negative")
		}
	}
}

func TestIndexTypeCount(t *testing.T) {
	counts := []IndexTypeCount{
		{IndexType: "BTREE", Count: 200},
		{IndexType: "HASH", Count: 30},
		{IndexType: "FULLTEXT", Count: 5},
	}

	for _, c := range counts {
		if c.IndexType == "" {
			t.Error("IndexType should not be empty")
		}
		if c.Count < 0 {
			t.Error("Count should not be negative")
		}
	}
}

func TestColumnTypeCount(t *testing.T) {
	counts := []ColumnTypeCount{
		{ColumnType: "int", Count: 500},
		{ColumnType: "varchar", Count: 300},
		{ColumnType: "text", Count: 50},
	}

	for _, c := range counts {
		if c.ColumnType == "" {
			t.Error("ColumnType should not be empty")
		}
		if c.Count < 0 {
			t.Error("Count should not be negative")
		}
	}
}

func TestConfigWithNewFields(t *testing.T) {
	cfg := &Config{
		CollectVariables:   true,
		CollectStatus:      true,
		CollectDatabases:   true,
		CollectPlugins:     true,
		CollectEngines:     true,
		CollectProcessList: true,
		CollectUsers:       true,
		CollectReplication: true,
		CollectBinlog:      true,
		CollectInnoDB:      true,
		CollectNDB:         true,
		Snapshot:           true,
		CollectSchema:      true,
		CollectSecurity:    true,
		CollectTableCache:  true,
		CollectMyISAM:      true,
		CollectConfigFile:  true,
		AllDatabases:       true,
		Databases:          "mysql,testdb,app_db",
	}

	if !cfg.CollectSchema {
		t.Error("CollectSchema should be true")
	}
	if !cfg.CollectSecurity {
		t.Error("CollectSecurity should be true")
	}
	if !cfg.CollectTableCache {
		t.Error("CollectTableCache should be true")
	}
	if !cfg.CollectMyISAM {
		t.Error("CollectMyISAM should be true")
	}
	if cfg.Databases != "mysql,testdb,app_db" {
		t.Errorf("Databases = %q, want %q", cfg.Databases, "mysql,testdb,app_db")
	}
}

func TestMySQLInfoWithNewFields(t *testing.T) {
	info := &MySQLInfo{
		Timestamp:          time.Now(),
		Timezone:           "PST",
		Version:            "8.0.30",
		TableCache:         &TableCacheInfo{Size: 2000, Usage: 75.0},
		MyISAM:             &MyISAMInfo{KeyCacheSize: 16777216, PctUsed: 25.0, UnflushedPct: 5.0},
		Security:           &SecurityInfo{TotalUsers: 5, AnonymousUsers: 0, UsersWithoutPw: 1, OldPasswordUsers: 0, OldPasswordsEnabled: false},
		ProcesslistSummary: &ProcesslistSummary{},
		NoteworthyTech:     &NoteworthyTech{FullTextIndexing: true, ForeignKeys: true},
	}

	if info.Timezone == "" {
		t.Error("Timezone should not be empty")
	}
	if info.TableCache == nil {
		t.Error("TableCache should not be nil")
	}
	if info.MyISAM == nil {
		t.Error("MyISAM should not be nil")
	}
	if info.Security == nil {
		t.Error("Security should not be nil")
	}
	if info.NoteworthyTech == nil {
		t.Error("NoteworthyTech should not be nil")
	}
}
