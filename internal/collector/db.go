package collector

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strconv"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// DB MySQL 数据库连接封装
type DB struct {
	*sql.DB
	cfg     *DBConfig
	version string
	major   int
	minor   int
	patch   int
}

var versionRegex = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)`)

func parseMySQLVersion(version string) (int, int, int, error) {
	matches := versionRegex.FindStringSubmatch(version)
	if len(matches) < 4 {
		return 0, 0, 0, fmt.Errorf("invalid version format: %s", version)
	}
	major, err := strconv.Atoi(matches[1])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("parse major version: %w", err)
	}
	minor, err := strconv.Atoi(matches[2])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("parse minor version: %w", err)
	}
	patch, err := strconv.Atoi(matches[3])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("parse patch version: %w", err)
	}
	return major, minor, patch, nil
}

// IsVersionAtLeast checks if current MySQL version is at least major.minor
func (db *DB) IsVersionAtLeast(major, minor int) bool {
	if db.major > major {
		return true
	}
	if db.major == major && db.minor >= minor {
		return true
	}
	return false
}

// IsVersionAtLeastPatch checks if current MySQL version is at least major.minor.patch
func (db *DB) IsVersionAtLeastPatch(major, minor, patch int) bool {
	if db.major > major {
		return true
	}
	if db.major == major {
		if db.minor > minor {
			return true
		}
		if db.minor == minor && db.patch >= patch {
			return true
		}
	}
	return false
}

// Version returns the raw version string
func (db *DB) Version() string {
	return db.version
}

// NewDB 创建数据库连接
func NewDB(cfg *DBConfig) (*DB, error) {
	// Set defaults
	if cfg.MaxOpenConns == 0 {
		cfg.MaxOpenConns = 5
	}
	if cfg.MaxIdleConns == 0 {
		cfg.MaxIdleConns = 2
	}
	if cfg.ConnMaxLifetime == 0 {
		cfg.ConnMaxLifetime = time.Hour
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
	}

	db, err := sql.Open("mysql", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	// Verify connection
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping mysql: %w", err)
	}

	var version string
	if err := db.QueryRowContext(ctx, "SELECT VERSION()").Scan(&version); err != nil {
		return nil, fmt.Errorf("get version: %w", err)
	}

	major, minor, patch, err := parseMySQLVersion(version)
	if err != nil {
		return nil, fmt.Errorf("parse version: %w", err)
	}

	return &DB{
		DB:      db,
		cfg:     cfg,
		version: version,
		major:   major,
		minor:   minor,
		patch:   patch,
	}, nil
}

// NewDBWithDSN 使用 DSN 字符串创建数据库连接
func NewDBWithDSN(dsn string, timeout time.Duration) (*DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(time.Hour)

	// Set timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	// Verify connection
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping mysql: %w", err)
	}

	var version string
	if err := db.QueryRowContext(ctx, "SELECT VERSION()").Scan(&version); err != nil {
		return nil, fmt.Errorf("get version: %w", err)
	}

	major, minor, patch, err := parseMySQLVersion(version)
	if err != nil {
		return nil, fmt.Errorf("parse version: %w", err)
	}

	return &DB{
		DB: db,
		cfg: &DBConfig{
			Timeout: timeout,
		},
		version: version,
		major:   major,
		minor:   minor,
		patch:   patch,
	}, nil
}

// QueryRow 执行单行查询
func (db *DB) QueryRow(ctx context.Context, query string, args ...any) *sql.Row {
	return db.DB.QueryRowContext(ctx, query, args...)
}

// Query 执行多行查询
func (db *DB) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return db.DB.QueryContext(ctx, query, args...)
}

// Exec 执行语句
func (db *DB) Exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return db.DB.ExecContext(ctx, query, args...)
}

// BeginTx 开始事务
func (db *DB) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return db.DB.BeginTx(ctx, opts)
}

// Ping 检查连接
func (db *DB) Ping(ctx context.Context) error {
	return db.DB.PingContext(ctx)
}

// Close 关闭连接
func (db *DB) Close() error {
	return db.DB.Close()
}

// GetServerVersion 获取服务器版本
func (db *DB) GetServerVersion(ctx context.Context) (string, error) {
	var version string
	err := db.QueryRow(ctx, "SELECT VERSION()").Scan(&version)
	if err != nil {
		return "", err
	}
	return version, nil
}

// GetUptime 获取运行时间（秒）
func (db *DB) GetUptime(ctx context.Context) (uint64, error) {
	var uptime uint64
	err := db.QueryRow(ctx, "SHOW GLOBAL STATUS LIKE 'Uptime'").Scan(&uptime)
	if err != nil {
		return 0, err
	}
	return uptime, nil
}

// ShowVariables 执行 SHOW VARIABLES
func (db *DB) ShowVariables(ctx context.Context) (map[string]string, error) {
	rows, err := db.Query(ctx, "SHOW GLOBAL VARIABLES")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]string)
	for rows.Next() {
		var varName, varValue string
		if err := rows.Scan(&varName, &varValue); err != nil {
			return nil, err
		}
		result[varName] = varValue
	}

	return result, rows.Err()
}

// ShowStatus 执行 SHOW GLOBAL STATUS
func (db *DB) ShowStatus(ctx context.Context) (map[string]string, error) {
	rows, err := db.Query(ctx, "SHOW GLOBAL STATUS")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]string)
	for rows.Next() {
		var varName, varValue string
		if err := rows.Scan(&varName, &varValue); err != nil {
			return nil, err
		}
		result[varName] = varValue
	}

	return result, rows.Err()
}

// ShowDatabases 执行 SHOW DATABASES
func (db *DB) ShowDatabases(ctx context.Context) ([]string, error) {
	rows, err := db.Query(ctx, "SHOW DATABASES")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var databases []string
	for rows.Next() {
		var dbName string
		if err := rows.Scan(&dbName); err != nil {
			return nil, err
		}
		databases = append(databases, dbName)
	}

	return databases, rows.Err()
}

// ShowPlugins 执行 SHOW PLUGINS
func (db *DB) ShowPlugins(ctx context.Context) ([]*PluginInfo, error) {
	rows, err := db.Query(ctx, "SHOW PLUGINS")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plugins []*PluginInfo
	for rows.Next() {
		p := &PluginInfo{}
		var loadVersion any
		if err := rows.Scan(
			&p.Name,
			&p.Version,
			&p.Status,
			&p.Type,
			&p.Library,
			&p.License,
			&loadVersion,
		); err != nil {
			return nil, err
		}
		if loadVersion != nil {
			switch v := loadVersion.(type) {
			case int64:
				p.LoadVersion = uint64(v)
			}
		}
		plugins = append(plugins, p)
	}

	return plugins, rows.Err()
}

// ShowEngines 执行 SHOW ENGINES
func (db *DB) ShowEngines(ctx context.Context) ([]*EngineInfo, error) {
	rows, err := db.Query(ctx, "SHOW ENGINES")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var engines []*EngineInfo
	for rows.Next() {
		e := &EngineInfo{}
		var support any
		if err := rows.Scan(
			&e.Name,
			&support,
			&e.Status,
			&e.Comment,
		); err != nil {
			return nil, err
		}
		if s, ok := support.(string); ok {
			e.Support = s
			e.Transactions = s == "YES" || s == "DEFAULT"
			e.XA = s == "YES" || s == "DEFAULT"
			e.Savepoints = s == "YES" || s == "DEFAULT"
		}
		engines = append(engines, e)
	}

	return engines, rows.Err()
}

// ShowProcessList 执行 SHOW PROCESSLIST
func (db *DB) ShowProcessList(ctx context.Context) ([]*ProcessInfo, error) {
	rows, err := db.Query(ctx, "SHOW FULL PROCESSLIST")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var processes []*ProcessInfo
	for rows.Next() {
		p := &ProcessInfo{}
		var info any
		if err := rows.Scan(
			&p.ID,
			&p.User,
			&p.Host,
			&p.DB,
			&p.Command,
			&p.Time,
			&p.State,
			&info,
		); err != nil {
			return nil, err
		}
		if info != nil {
			p.Info, _ = info.(string)
		}
		processes = append(processes, p)
	}

	return processes, rows.Err()
}

func (db *DB) ShowSlaveStatus(ctx context.Context) ([]map[string]any, error) {
	query := "SHOW SLAVE STATUS"
	if db.IsVersionAtLeastPatch(8, 0, 22) {
		query = "SHOW REPLICA STATUS"
	}
	rows, err := db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Get column names
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var results []map[string]any
	for rows.Next() {
		// Create a slice of any with same length as columns
		values := make([]any, len(columns))
		valuePtrs := make([]any, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}

		row := make(map[string]any)
		for i, col := range columns {
			row[col] = values[i]
		}
		results = append(results, row)
	}

	return results, rows.Err()
}

// ShowMasterStatus 执行 SHOW MASTER STATUS
func (db *DB) ShowMasterStatus(ctx context.Context) (map[string]any, error) {
	rows, err := db.Query(ctx, "SHOW MASTER STATUS")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	if !rows.Next() {
		return nil, nil // No master status (not a master)
	}

	values := make([]any, len(columns))
	valuePtrs := make([]any, len(columns))
	for i := range values {
		valuePtrs[i] = &values[i]
	}

	if err := rows.Scan(valuePtrs...); err != nil {
		return nil, err
	}

	result := make(map[string]any)
	for i, col := range columns {
		result[col] = values[i]
	}

	return result, nil
}

// ShowMasterLogs 执行 SHOW MASTER LOGS
func (db *DB) ShowMasterLogs(ctx context.Context) ([]BinlogFile, error) {
	rows, err := db.Query(ctx, "SHOW MASTER LOGS")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []BinlogFile
	for rows.Next() {
		var f BinlogFile
		if err := rows.Scan(&f.FileName, &f.FileSize); err != nil {
			return nil, err
		}
		files = append(files, f)
	}

	return files, rows.Err()
}

// ShowEngineInnoDBStatus 执行 SHOW ENGINE INNODB STATUS
func (db *DB) ShowEngineInnoDBStatus(ctx context.Context) (string, error) {
	rows, err := db.Query(ctx, "SHOW ENGINE INNODB STATUS")
	if err != nil {
		return "", err
	}
	defer rows.Close()

	if rows.Next() {
		var engine, status string
		var info any
		if err := rows.Scan(&engine, &status, &info, &info); err != nil {
			return "", err
		}
		if info != nil {
			return info.(string), nil
		}
	}

	return "", nil
}

// ShowEngineNDBStatus 执行 SHOW ENGINE NDB STATUS
func (db *DB) ShowEngineNDBStatus(ctx context.Context) (string, error) {
	rows, err := db.Query(ctx, "SHOW ENGINE NDB STATUS")
	if err != nil {
		return "", err
	}
	defer rows.Close()

	if rows.Next() {
		var engine, status string
		var info any
		if err := rows.Scan(&engine, &status, &info, &info); err != nil {
			return "", err
		}
		if info != nil {
			return info.(string), nil
		}
	}

	return "", nil
}

func (db *DB) SelectFromUser(ctx context.Context) ([]*UserStat, error) {
	baseColumns := `User, Host, plugin, 
		Select_priv, Insert_priv, Update_priv, Delete_priv,
		Create_priv, Drop_priv, Reload_priv, Shutdown_priv,
		Process_priv, File_priv, Grant_priv, References_priv,
		Index_priv, Alter_priv, Show_db_priv, Super_priv,
		Create_tmp_table_priv, Lock_tables_priv, Execute_priv,
		Repl_slave_priv, Repl_client_priv, Create_view_priv,
		Show_view_priv, Create_routine_priv, Alter_routine_priv,
		Create_user_priv, Event_priv, Trigger_priv,
		Create_tablespace_priv, ssl_type, ssl_cipher,
		x509_issuer, x509_subject,
		max_questions, max_updates, max_connections, max_user_connections,
		password, password_expired`

	query := "SELECT " + baseColumns + " FROM mysql.user"

	rows, err := db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*UserStat
	for rows.Next() {
		u := &UserStat{}
		var plugin, password, passwordExpired any

		err := rows.Scan(
			&u.User, &u.Host, &plugin,
			&u.SelectPriv, &u.InsertPriv, &u.UpdatePriv, &u.DeletePriv,
			&u.CreatePriv, &u.DropPriv, &u.ReloadPriv, &u.ShutdownPriv,
			&u.ProcessPriv, &u.FilePriv, &u.GrantPriv, &u.ReferencesPriv,
			&u.IndexPriv, &u.AlterPriv, &u.ShowDbPriv, &u.SuperPriv,
			&u.CreateTmpTablePriv, &u.LockTablesPriv, &u.ExecutePriv,
			&u.ReplSlavePriv, &u.ReplClientPriv, &u.CreateViewPriv,
			&u.ShowViewPriv, &u.CreateRoutinePriv, &u.AlterRoutinePriv,
			&u.CreateUserPriv, &u.EventPriv, &u.TriggerPriv,
			&u.CreateTablespacePriv, &u.SSLType, &u.SSLCipher,
			&u.X509Issuer, &u.X509Subject,
			&u.MaxQuestions, &u.MaxUpdates, &u.MaxConnections, &u.MaxUserConnections,
			&plugin, &password, &passwordExpired,
		)
		if err != nil {
			return nil, err
		}

		if plugin != nil {
			if p, ok := plugin.(string); ok {
				u.Plugin = p
			}
		}
		if password != nil {
			if p, ok := password.(string); ok {
				u.Password = p
			}
		}
		if passwordExpired != nil {
			if p, ok := passwordExpired.(string); ok {
				u.PasswordExpired = p == "Y"
			}
		}

		users = append(users, u)
	}

	return users, rows.Err()
}

// GetSchemaStats 获取数据库对象统计
func (db *DB) GetSchemaStats(ctx context.Context, dbName string) ([]SchemaStats, error) {
	query := `
		SELECT 
			TABLE_SCHEMA as db_name,
			COUNT(*) as tables
		FROM information_schema.TABLES 
		WHERE TABLE_SCHEMA = ?
		GROUP BY TABLE_SCHEMA
	`
	rows, err := db.Query(ctx, query, dbName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []SchemaStats
	for rows.Next() {
		var s SchemaStats
		if err := rows.Scan(&s.Database, &s.Tables); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}

// GetAllSchemaStats 获取所有数据库对象统计
func (db *DB) GetAllSchemaStats(ctx context.Context) ([]SchemaStats, error) {
	query := `
		SELECT 
			TABLE_SCHEMA as db_name,
			COUNT(*) as tables
		FROM information_schema.TABLES 
		WHERE TABLE_SCHEMA NOT IN ('information_schema', 'performance_schema', 'mysql', 'sys')
		GROUP BY TABLE_SCHEMA
	`
	rows, err := db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []SchemaStats
	for rows.Next() {
		var s SchemaStats
		if err := rows.Scan(&s.Database, &s.Tables); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}

// GetViewCount 获取视图数量
func (db *DB) GetViewCount(ctx context.Context, dbName string) (int, error) {
	var count int
	err := db.QueryRow(ctx, `
		SELECT COUNT(*) FROM information_schema.VIEWS WHERE TABLE_SCHEMA = ?
	`, dbName).Scan(&count)
	return count, err
}

// GetAllViewCounts 获取所有数据库视图数量
func (db *DB) GetAllViewCounts(ctx context.Context) (map[string]int, error) {
	rows, err := db.Query(ctx, `
		SELECT TABLE_SCHEMA, COUNT(*) FROM information_schema.VIEWS 
		WHERE TABLE_SCHEMA NOT IN ('information_schema', 'performance_schema', 'mysql', 'sys')
		GROUP BY TABLE_SCHEMA
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]int)
	for rows.Next() {
		var dbName string
		var count int
		if err := rows.Scan(&dbName, &count); err != nil {
			return nil, err
		}
		result[dbName] = count
	}
	return result, rows.Err()
}

// GetEngineTableCounts 获取按存储引擎统计的表数量
func (db *DB) GetEngineTableCounts(ctx context.Context) ([]EngineTableCount, error) {
	rows, err := db.Query(ctx, `
		SELECT ENGINE, COUNT(*) as count
		FROM information_schema.TABLES 
		WHERE TABLE_SCHEMA NOT IN ('information_schema', 'performance_schema', 'mysql', 'sys')
		AND ENGINE IS NOT NULL
		GROUP BY ENGINE
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var counts []EngineTableCount
	for rows.Next() {
		var c EngineTableCount
		if err := rows.Scan(&c.Engine, &c.Count); err != nil {
			return nil, err
		}
		counts = append(counts, c)
	}
	return counts, rows.Err()
}

// GetIndexTypeCounts 获取按索引类型统计的数量
func (db *DB) GetIndexTypeCounts(ctx context.Context) ([]IndexTypeCount, error) {
	rows, err := db.Query(ctx, `
		SELECT INDEX_TYPE, COUNT(*) as count
		FROM information_schema.STATISTICS 
		WHERE TABLE_SCHEMA NOT IN ('information_schema', 'performance_schema', 'mysql', 'sys')
		GROUP BY INDEX_TYPE
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var counts []IndexTypeCount
	for rows.Next() {
		var c IndexTypeCount
		if err := rows.Scan(&c.IndexType, &c.Count); err != nil {
			return nil, err
		}
		counts = append(counts, c)
	}
	return counts, rows.Err()
}

// GetColumnTypeCounts 获取按列类型统计的数量
func (db *DB) GetColumnTypeCounts(ctx context.Context) ([]ColumnTypeCount, error) {
	rows, err := db.Query(ctx, `
		SELECT 
			CASE 
				WHEN DATA_TYPE IN ('varchar', 'char') THEN 'char'
				WHEN DATA_TYPE IN ('tinyint', 'smallint', 'mediumint', 'int', 'bigint') THEN 'int'
				WHEN DATA_TYPE IN ('float', 'double', 'decimal') THEN 'numeric'
				WHEN DATA_TYPE = 'text' THEN 'text'
				WHEN DATA_TYPE = 'datetime' THEN 'datetime'
				WHEN DATA_TYPE = 'timestamp' THEN 'timestamp'
				WHEN DATA_TYPE = 'date' THEN 'date'
				WHEN DATA_TYPE = 'time' THEN 'time'
				WHEN DATA_TYPE = 'year' THEN 'year'
				WHEN DATA_TYPE = 'blob' THEN 'blob'
				ELSE DATA_TYPE
			END as col_type,
			COUNT(*) as count
		FROM information_schema.COLUMNS 
		WHERE TABLE_SCHEMA NOT IN ('information_schema', 'performance_schema', 'mysql', 'sys')
		GROUP BY col_type
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var counts []ColumnTypeCount
	for rows.Next() {
		var c ColumnTypeCount
		if err := rows.Scan(&c.ColumnType, &c.Count); err != nil {
			return nil, err
		}
		counts = append(counts, c)
	}
	return counts, rows.Err()
}

// GetSecurityInfo 获取安全信息
func (db *DB) GetSecurityInfo(ctx context.Context) (*SecurityInfo, error) {
	info := &SecurityInfo{}

	var totalUsers, anonUsers, usersWithoutPw, oldPwUsers int
	err := db.QueryRow(ctx, `
		SELECT 
			COUNT(*) as total,
			SUM(CASE WHEN User = '' THEN 1 ELSE 0 END) as anon,
			SUM(CASE WHEN password = '' OR password IS NULL THEN 1 ELSE 0 END) as no_pw,
			SUM(CASE WHEN plugin = 'mysql_old_password' THEN 1 ELSE 0 END) as old_pw
		FROM mysql.user
	`).Scan(&totalUsers, &anonUsers, &usersWithoutPw, &oldPwUsers)
	if err != nil {
		return nil, err
	}

	info.TotalUsers = totalUsers
	info.AnonymousUsers = anonUsers
	info.UsersWithoutPw = usersWithoutPw
	info.OldPasswordUsers = oldPwUsers

	var oldPwEnabled string
	err = db.QueryRow(ctx, "SHOW VARIABLES LIKE 'old_passwords'").Scan(&oldPwEnabled, &oldPwEnabled)
	if err == nil {
		info.OldPasswordsEnabled = oldPwEnabled == "ON"
	}

	return info, nil
}

// GetTableCacheInfo 获取表缓存信息
func (db *DB) GetTableCacheInfo(ctx context.Context) (*TableCacheInfo, error) {
	info := &TableCacheInfo{}

	var tableCacheSize uint64 = 0
	err := db.QueryRow(ctx, "SHOW VARIABLES LIKE 'table_open_cache'").Scan(&tableCacheSize, &tableCacheSize)
	if err == nil {
		info.Size = tableCacheSize
	}

	// Get table cache usage from status
	var openTables uint64 = 0
	err = db.QueryRow(ctx, "SHOW GLOBAL STATUS LIKE 'Open_tables'").Scan(&openTables, &openTables)
	if err == nil && info.Size > 0 {
		info.Usage = float64(openTables) / float64(info.Size) * 100
	}

	return info, nil
}

// GetMyISAMInfo 获取 MyISAM 引擎信息
func (db *DB) GetMyISAMInfo(ctx context.Context) (*MyISAMInfo, error) {
	info := &MyISAMInfo{}

	var keyCacheSize uint64 = 0
	err := db.QueryRow(ctx, "SHOW VARIABLES LIKE 'key_buffer_size'").Scan(&keyCacheSize, &keyCacheSize)
	if err == nil {
		info.KeyCacheSize = keyCacheSize
	}

	// Get key cache usage
	var keyBlocksUnused uint64 = 0
	err = db.QueryRow(ctx, "SHOW GLOBAL STATUS LIKE 'Key_blocks_unused'").Scan(&keyBlocksUnused, &keyBlocksUnused)
	if err == nil && keyCacheSize > 0 {
		var keyBlocksUsed uint64 = 0
		if err := db.QueryRow(ctx, "SHOW GLOBAL STATUS LIKE 'Key_blocks_used'").Scan(&keyBlocksUsed, &keyBlocksUsed); err == nil && keyBlocksUsed > 0 {
			info.PctUsed = float64(keyBlocksUsed) / float64(keyBlocksUsed+keyBlocksUnused) * 100
		}
	}

	// Get unflushed blocks
	var keyBlocksNotFlushed uint64 = 0
	err = db.QueryRow(ctx, "SHOW GLOBAL STATUS LIKE 'Key_blocks_not_flushed'").Scan(&keyBlocksNotFlushed, &keyBlocksNotFlushed)
	if err == nil && keyCacheSize > 0 && keyBlocksUnused+keyBlocksNotFlushed > 0 {
		info.UnflushedPct = float64(keyBlocksNotFlushed) / float64(keyBlocksUnused+keyBlocksNotFlushed) * 100
	}

	return info, nil
}

// GetNoteworthyTech 获取关键技术检测
func (db *DB) GetNoteworthyTech(ctx context.Context) (*NoteworthyTech, error) {
	tech := &NoteworthyTech{}

	// Check for Full Text Indexes
	var ftCount int
	err := db.QueryRow(ctx, `
		SELECT COUNT(*) FROM information_schema.STATISTICS 
		WHERE INDEX_TYPE = 'FULLTEXT'
		AND TABLE_SCHEMA NOT IN ('information_schema', 'performance_schema', 'mysql', 'sys')
	`).Scan(&ftCount)
	if err == nil {
		tech.FullTextIndexing = ftCount > 0
	}

	// Check for Geospatial types
	var geoCount int
	err = db.QueryRow(ctx, `
		SELECT COUNT(*) FROM information_schema.COLUMNS 
		WHERE DATA_TYPE = 'geometry' OR DATA_TYPE LIKE '%point%' OR DATA_TYPE LIKE '%polygon%'
		AND TABLE_SCHEMA NOT IN ('information_schema', 'performance_schema', 'mysql', 'sys')
	`).Scan(&geoCount)
	if err == nil {
		tech.GeospatialTypes = geoCount > 0
	}

	// Check for Foreign Keys
	var fkCount int
	err = db.QueryRow(ctx, `
		SELECT COUNT(*) FROM information_schema.TABLE_CONSTRAINTS 
		WHERE CONSTRAINT_TYPE = 'FOREIGN KEY'
		AND TABLE_SCHEMA NOT IN ('information_schema', 'performance_schema', 'mysql', 'sys')
	`).Scan(&fkCount)
	if err == nil {
		tech.ForeignKeys = fkCount > 0
	}

	// Check for Partitioning
	var partCount int
	err = db.QueryRow(ctx, `
		SELECT COUNT(*) FROM information_schema.PARTITIONS 
		WHERE TABLE_SCHEMA NOT IN ('information_schema', 'performance_schema', 'mysql', 'sys')
		AND PARTITION_NAME IS NOT NULL
	`).Scan(&partCount)
	if err == nil {
		tech.Partitioning = partCount > 0
	}

	if db.IsVersionAtLeast(5, 7) {
		var compCount int
		err = db.QueryRow(ctx, `
			SELECT COUNT(*) FROM information_schema.INNODB_TABLESPACES 
			WHERE ROW_FORMAT = 'Compressed' OR ROW_FORMAT = 'Dynamic'
		`).Scan(&compCount)
		if err == nil {
			tech.InnoDBCompression = compCount > 0
		}
	}

	// Check SSL
	var haveSSL, haveSSLVal string
	err = db.QueryRow(ctx, "SHOW VARIABLES LIKE 'have_ssl'").Scan(&haveSSL, &haveSSLVal)
	if err == nil {
		tech.SSL = haveSSLVal == "YES"
	}

	if !db.IsVersionAtLeast(5, 7) {
		var delayInsert string
		err = db.QueryRow(ctx, "SHOW VARIABLES LIKE 'delayed_insert_limit'").Scan(&delayInsert, &delayInsert)
		if err == nil {
			tech.DelayedInsert = delayInsert != ""
		}
	}

	// Check XA Support
	var xaVar string
	err = db.QueryRow(ctx, "SHOW VARIABLES LIKE 'innodb_support_xa'").Scan(&xaVar, &xaVar)
	if err == nil {
		tech.XATransactions = xaVar == "ON"
	}

	var ndbVar string
	err = db.QueryRow(ctx, "SHOW VARIABLES LIKE 'ndb_cluster_connection_pool'").Scan(&ndbVar, &ndbVar)
	if err == nil {
		tech.NDBCluster = ndbVar != ""
	}

	if db.IsVersionAtLeast(5, 1) {
		var prepStmtCount int
		err = db.QueryRow(ctx, "SHOW GLOBAL STATUS LIKE 'Prepared_statements_count'").Scan(&prepStmtCount, &prepStmtCount)
		if err == nil {
			tech.PreparedStatements = prepStmtCount > 0
			tech.PreparedStatementCount = prepStmtCount
		}
	}

	return tech, nil
}
