package collector

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// DB MySQL 数据库连接封装
type DB struct {
	*sql.DB
	cfg *DBConfig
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

	return &DB{
		DB:  db,
		cfg: cfg,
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

	return &DB{
		DB: db,
		cfg: &DBConfig{
			Timeout: timeout,
		},
	}, nil
}

// QueryRow 执行单行查询
func (db *DB) QueryRow(ctx context.Context, query string, args ...interface{}) *sql.Row {
	return db.DB.QueryRowContext(ctx, query, args...)
}

// Query 执行多行查询
func (db *DB) Query(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	return db.DB.QueryContext(ctx, query, args...)
}

// Exec 执行语句
func (db *DB) Exec(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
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
		var loadVersion interface{}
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
		var support interface{}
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
		var info interface{}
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

// ShowSlaveStatus 执行 SHOW SLAVE STATUS
func (db *DB) ShowSlaveStatus(ctx context.Context) ([]map[string]interface{}, error) {
	rows, err := db.Query(ctx, "SHOW SLAVE STATUS")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Get column names
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var results []map[string]interface{}
	for rows.Next() {
		// Create a slice of interface{} with same length as columns
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}

		row := make(map[string]interface{})
		for i, col := range columns {
			row[col] = values[i]
		}
		results = append(results, row)
	}

	return results, rows.Err()
}

// ShowMasterStatus 执行 SHOW MASTER STATUS
func (db *DB) ShowMasterStatus(ctx context.Context) (map[string]interface{}, error) {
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

	values := make([]interface{}, len(columns))
	valuePtrs := make([]interface{}, len(columns))
	for i := range values {
		valuePtrs[i] = &values[i]
	}

	if err := rows.Scan(valuePtrs...); err != nil {
		return nil, err
	}

	result := make(map[string]interface{})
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
		var info interface{}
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
		var info interface{}
		if err := rows.Scan(&engine, &status, &info, &info); err != nil {
			return "", err
		}
		if info != nil {
			return info.(string), nil
		}
	}

	return "", nil
}

// SelectFromUser 执行用户查询
func (db *DB) SelectFromUser(ctx context.Context) ([]*UserStat, error) {
	rows, err := db.Query(ctx, `
		SELECT 
			User, Host, plugin, 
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
			plugin, password, password_expired, password_last_changed,
			password_lifetime, account_locked, account_locked_time,
			create_login_priv
		FROM mysql.user
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*UserStat
	for rows.Next() {
		u := &UserStat{}
		var plugin, password, passwordExpired, accountLocked interface{}
		var accountLockedTime, passwordLastChanged interface{}
		var passwordLifetime *uint16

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
			&plugin, &password, &passwordExpired, &passwordLastChanged,
			&passwordLifetime, &accountLocked, &accountLockedTime,
			&u.CreateLoginPriv,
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
		if accountLocked != nil {
			if a, ok := accountLocked.(string); ok {
				u.AccountLocked = a == "Y"
			}
		}

		users = append(users, u)
	}

	return users, rows.Err()
}
