package collector

import (
	"context"
	"strconv"
	"time"

	l "github.com/SisyphusSQ/summary-mysql/pkg/log"
)

func parseUintSafe(s string) uint64 {
	if s == "" {
		return 0
	}
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0
	}
	return v
}

// Collector MySQL 采集器接口
type Collector interface {
	Collect(ctx context.Context) (*MySQLInfo, error)
	Name() string
}

// MySQLCollector MySQL 采集器实现
type MySQLCollector struct {
	db   *DB
	cfg  *Config
	opts *options
}

type options struct {
	snapshotInterval time.Duration
}

// Option 采集器选项
type Option func(*options)

// WithSnapshotInterval 设置快照间隔（用于 QPS/TPS 计算）
func WithSnapshotInterval(interval time.Duration) Option {
	return func(o *options) { o.snapshotInterval = interval }
}

// NewMySQLCollector 创建 MySQL 采集器
func NewMySQLCollector(db *DB, cfg *Config, opts ...Option) *MySQLCollector {
	o := &options{
		snapshotInterval: 10 * time.Second,
	}
	for _, opt := range opts {
		opt(o)
	}

	return &MySQLCollector{
		db:   db,
		cfg:  cfg,
		opts: o,
	}
}

func (c *MySQLCollector) Name() string {
	return "mysql"
}

// Collect 执行完整的 MySQL 信息采集
func (c *MySQLCollector) Collect(ctx context.Context) (*MySQLInfo, error) {
	l.Logger.Infof("start collecting MySQL info")
	start := time.Now()
	defer func() {
		l.Logger.Infof("MySQL collection completed in %v", time.Since(start))
	}()

	info := &MySQLInfo{
		Timestamp: time.Now(),
	}

	var errs []error

	// Collect basic info
	if err := c.collectBasicInfo(ctx, info); err != nil {
		errs = append(errs, err)
	}

	// Collect variables (if enabled)
	if c.cfg.CollectVariables {
		if err := c.collectVariables(ctx, info); err != nil {
			errs = append(errs, err)
		}
	}

	// Collect status (if enabled)
	if c.cfg.CollectStatus {
		if err := c.collectStatus(ctx, info); err != nil {
			errs = append(errs, err)
		}
	}

	// Collect databases (if enabled)
	if c.cfg.CollectDatabases {
		if err := c.collectDatabases(ctx, info); err != nil {
			errs = append(errs, err)
		}
	}

	// Collect plugins (if enabled)
	if c.cfg.CollectPlugins {
		if err := c.collectPlugins(ctx, info); err != nil {
			errs = append(errs, err)
		}
	}

	// Collect engines (if enabled)
	if c.cfg.CollectEngines {
		if err := c.collectEngines(ctx, info); err != nil {
			errs = append(errs, err)
		}
	}

	// Collect process list (if enabled)
	if c.cfg.CollectProcessList {
		if err := c.collectProcessList(ctx, info); err != nil {
			errs = append(errs, err)
		}
	}

	// Collect users (if enabled)
	if c.cfg.CollectUsers {
		if err := c.collectUsers(ctx, info); err != nil {
			errs = append(errs, err)
		}
	}

	// Collect replication (if enabled)
	if c.cfg.CollectReplication {
		if err := c.collectReplication(ctx, info); err != nil {
			errs = append(errs, err)
		}
	}

	// Collect binlog (if enabled)
	if c.cfg.CollectBinlog {
		if err := c.collectBinlog(ctx, info); err != nil {
			errs = append(errs, err)
		}
	}

	// Collect InnoDB status (if enabled)
	if c.cfg.CollectInnoDB {
		if err := c.collectInnoDB(ctx, info); err != nil {
			errs = append(errs, err)
		}
	}

	// Collect NDB status (if enabled)
	if c.cfg.CollectNDB {
		if err := c.collectNDB(ctx, info); err != nil {
			errs = append(errs, err)
		}
	}

	// Snapshot for QPS/TPS calculation (if enabled)
	if c.cfg.Snapshot {
		if err := c.collectSnapshot(ctx, info); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		l.Logger.Warnf("collection completed with %d errors", len(errs))
	}

	return info, nil
}

// collectBasicInfo 采集基础信息
func (c *MySQLCollector) collectBasicInfo(ctx context.Context, info *MySQLInfo) error {
	version, err := c.db.GetServerVersion(ctx)
	if err != nil {
		return err
	}
	info.Version = version

	// Get some basic variables
	vars, err := c.db.ShowVariables(ctx)
	if err != nil {
		return err
	}
	info.HostInfo = vars["hostname"]

	return nil
}

// collectVariables 采集全局变量
func (c *MySQLCollector) collectVariables(ctx context.Context, info *MySQLInfo) error {
	vars, err := c.db.ShowVariables(ctx)
	if err != nil {
		return err
	}
	info.Variables = vars
	return nil
}

// collectStatus 采集全局状态
func (c *MySQLCollector) collectStatus(ctx context.Context, info *MySQLInfo) error {
	status, err := c.db.ShowStatus(ctx)
	if err != nil {
		return err
	}
	info.Status = status
	return nil
}

// collectDatabases 采集数据库列表
func (c *MySQLCollector) collectDatabases(ctx context.Context, info *MySQLInfo) error {
	databases, err := c.db.ShowDatabases(ctx)
	if err != nil {
		return err
	}
	info.Databases = databases
	return nil
}

// collectPlugins 采集插件信息
func (c *MySQLCollector) collectPlugins(ctx context.Context, info *MySQLInfo) error {
	plugins, err := c.db.ShowPlugins(ctx)
	if err != nil {
		return err
	}
	info.Plugins = plugins
	return nil
}

// collectEngines 采集引擎信息
func (c *MySQLCollector) collectEngines(ctx context.Context, info *MySQLInfo) error {
	engines, err := c.db.ShowEngines(ctx)
	if err != nil {
		return err
	}
	info.Engines = engines
	return nil
}

// collectProcessList 采集进程列表
func (c *MySQLCollector) collectProcessList(ctx context.Context, info *MySQLInfo) error {
	processes, err := c.db.ShowProcessList(ctx)
	if err != nil {
		return err
	}
	info.ProcessList = processes
	return nil
}

// collectUsers 采集用户信息
func (c *MySQLCollector) collectUsers(ctx context.Context, info *MySQLInfo) error {
	users, err := c.db.SelectFromUser(ctx)
	if err != nil {
		return err
	}
	info.UserStats = users
	return nil
}

// collectReplication 采集复制信息
func (c *MySQLCollector) collectReplication(ctx context.Context, info *MySQLInfo) error {
	replication := &ReplicationInfo{}

	// Check if it's a slave
	slaveStatus, err := c.db.ShowSlaveStatus(ctx)
	if err != nil {
		return err
	}
	if len(slaveStatus) > 0 {
		replication.IsSlave = true
		// Parse first slave status (for multi-source replication, handle each)
		row := slaveStatus[0]
		if v, ok := row["Master_Host"].(string); ok {
			replication.MasterHost = v
		}
		if v, ok := row["Master_User"].(string); ok {
			replication.MasterUser = v
		}
		if v, ok := row["Master_Port"].(float64); ok {
			replication.MasterPort = uint32(v)
		}
		if v, ok := row["Master_Log_File"].(string); ok {
			replication.MasterLogFile = v
		}
		if v, ok := row["Read_Master_Log_Pos"].(float64); ok {
			replication.ReadMasterLogPos = uint64(v)
		}
		if v, ok := row["Relay_Log_File"].(string); ok {
			replication.RelayLogFile = v
		}
		if v, ok := row["Relay_Log_Pos"].(float64); ok {
			replication.RelayLogPos = uint64(v)
		}
		if v, ok := row["Relay_Master_Log_File"].(string); ok {
			replication.RelayMasterLogFile = v
		}
		if v, ok := row["Exec_Master_Log_Pos"].(float64); ok {
			replication.ExecMasterLogPos = uint64(v)
		}
		if v, ok := row["Slave_IO_Running"].(string); ok {
			replication.SlaveIORunning = v == "Yes"
		}
		if v, ok := row["Slave_SQL_Running"].(string); ok {
			replication.SlaveSQLRunning = v == "Yes"
		}
		if v, ok := row["Last_IO_Error"].(string); ok {
			replication.LastIOError = v
		}
		if v, ok := row["Last_SQL_Error"].(string); ok {
			replication.LastSQLError = v
		}
		if v, ok := row["Master_UUID"].(string); ok {
			replication.MasterUUID = v
		}
		if v, ok := row["SQL_Delay"].(float64); ok {
			replication.SQLDelay = int32(v)
		}
		if v, ok := row["Seconds_Behind_Master"].(float64); ok {
			seconds := int32(v)
			replication.SecondsBehindMaster = &seconds
		}
		if v, ok := row["Executed_Gtid_Set"].(string); ok {
			replication.GTIDExecuted = v
		}
		if v, ok := row["GTID_MODE"].(string); ok {
			replication.GTIDMode = v
		}
		if v, ok := row["Channel_Name"].(string); ok {
			replication.ChannelName = v
		}
	}

	// Check if it's a master
	masterStatus, err := c.db.ShowMasterStatus(ctx)
	if err != nil {
		return err
	}
	if masterStatus != nil {
		replication.IsMaster = true
		if v, ok := masterStatus["File"].(string); ok {
			replication.MasterLogFile = v
		}
		if v, ok := masterStatus["Position"].(float64); ok {
			replication.ReadMasterLogPos = uint64(v)
		}
		if v, ok := masterStatus["Executed_Gtid_Set"].(string); ok {
			replication.GTIDExecuted = v
		}
	}

	if replication.IsMaster || replication.IsSlave {
		info.Replication = replication
	}

	return nil
}

// collectBinlog 采集 Binlog 信息
func (c *MySQLCollector) collectBinlog(ctx context.Context, info *MySQLInfo) error {
	binlog := &BinlogInfo{}

	// Get binlog variables
	vars, err := c.db.ShowVariables(ctx)
	if err != nil {
		return err
	}

	binlog.LogBasename = vars["log_bin_basename"]
	binlog.MaxBinlogSize, _ = strconv.ParseUint(vars["max_binlog_size"], 10, 64)
	binlog.BinlogCacheSize, _ = strconv.ParseUint(vars["binlog_cache_size"], 10, 64)
	binlog.BinlogStmtCacheSize, _ = strconv.ParseUint(vars["binlog_stmt_cache_size"], 10, 64)
	binlog.BinlogFormat = vars["binlog_format"]
	binlog.BinlogRowImage = vars["binlog_row_image"]
	if syncBinlog, err := strconv.ParseInt(vars["sync_binlog"], 10, 64); err == nil {
		binlog.SyncBinlog = int32(syncBinlog)
	}

	// Get binlog files
	files, err := c.db.ShowMasterLogs(ctx)
	if err == nil {
		binlog.BinlogFiles = files
	}

	// Get GTID info
	status, err := c.db.ShowStatus(ctx)
	if err == nil {
		binlog.GTIDExecuted = status["Executed_Gtid_Set"]
		binlog.GTIDPurged = status["Gtid_purged"]
	}

	info.Binlog = binlog
	return nil
}

// collectInnoDB 采集 InnoDB 状态
func (c *MySQLCollector) collectInnoDB(ctx context.Context, info *MySQLInfo) error {
	innodb := &InnoDBInfo{}

	// Get InnoDB status
	status, err := c.db.ShowEngineInnoDBStatus(ctx)
	if err == nil && status != "" {
		innodb.Status = status
	}

	// Get InnoDB metrics from status
	statusMap, err := c.db.ShowStatus(ctx)
	if err == nil {
		metrics := &InnoDBMetrics{}

		if v, ok := statusMap["Innodb_buffer_pool_bytes_data"]; ok {
			if val, err := strconv.ParseUint(v, 10, 64); err == nil {
				// This is approximate buffer pool usage
				_ = val
			}
		}

		if v, ok := statusMap["Innodb_rows_inserted"]; ok {
			metrics.RowsInserted, _ = strconv.ParseUint(v, 10, 64)
		}
		if v, ok := statusMap["Innodb_rows_updated"]; ok {
			metrics.RowsUpdated, _ = strconv.ParseUint(v, 10, 64)
		}
		if v, ok := statusMap["Innodb_rows_deleted"]; ok {
			metrics.RowsDeleted, _ = strconv.ParseUint(v, 10, 64)
		}
		if v, ok := statusMap["Innodb_rows_read"]; ok {
			metrics.RowsRead, _ = strconv.ParseUint(v, 10, 64)
		}
		if v, ok := statusMap["Innodb_lock_waits"]; ok {
			metrics.LockWaits, _ = strconv.ParseUint(v, 10, 64)
		}

		innodb.Metrics = metrics
	}

	info.InnoDB = innodb
	return nil
}

// collectNDB 采集 NDB 状态
func (c *MySQLCollector) collectNDB(ctx context.Context, info *MySQLInfo) error {
	// Get NDB status
	status, err := c.db.ShowEngineNDBStatus(ctx)
	if err != nil || status == "" {
		// NDB not available
		return nil
	}

	ndb := &NDBInfo{
		Connected: true,
	}

	// Parse NDB status (simplified - full parsing would require more complex logic)
	// NDB status is typically a text output that needs custom parsing
	_ = status // Would need custom parsing for detailed NDB info

	info.NDB = ndb
	return nil
}

// collectSnapshot 采集快照（用于 QPS/TPS 计算）
func (c *MySQLCollector) collectSnapshot(ctx context.Context, info *MySQLInfo) error {
	// First snapshot
	runStats := &RunStats{}

	status, err := c.db.ShowStatus(ctx)
	if err != nil {
		return err
	}

	// Parse initial values with proper error handling
	runStats.Questions = parseUintSafe(status["Questions"])
	runStats.ComSelect = parseUintSafe(status["Com_select"])
	runStats.ComInsert = parseUintSafe(status["Com_insert"])
	runStats.ComUpdate = parseUintSafe(status["Com_update"])
	runStats.ComDelete = parseUintSafe(status["Com_delete"])
	runStats.ComCommit = parseUintSafe(status["Com_commit"])
	runStats.ComRollback = parseUintSafe(status["Com_rollback"])
	runStats.BytesReceived = parseUintSafe(status["Bytes_received"])
	runStats.BytesSent = parseUintSafe(status["Bytes_sent"])
	runStats.SlowQueries = parseUintSafe(status["Slow_queries"])
	runStats.ThreadsCached = parseUintSafe(status["Threads_cached"])
	runStats.ThreadsConnected = parseUintSafe(status["Threads_connected"])
	runStats.ThreadsCreated = parseUintSafe(status["Threads_created"])
	runStats.ThreadsRunning = parseUintSafe(status["Threads_running"])
	runStats.AbortedConnects = parseUintSafe(status["Aborted_connects"])
	runStats.AbortedClients = parseUintSafe(status["Aborted_clients"])

	runStats.Uptime = parseUintSafe(status["Uptime"])
	runStats.UptimeSinceFlush = parseUintSafe(status["Uptime_since_flush_status"])

	l.Logger.Infof("waiting %v for snapshot...", c.opts.snapshotInterval)

	select {
	case <-time.After(c.opts.snapshotInterval):
	case <-ctx.Done():
		return ctx.Err()
	}

	status2, err := c.db.ShowStatus(ctx)
	if err != nil {
		return err
	}

	elapsed := c.opts.snapshotInterval.Seconds()

	questions2 := parseUintSafe(status2["Questions"])
	runStats.QPS = float64(questions2-runStats.Questions) / elapsed

	comSelect2 := parseUintSafe(status2["Com_select"])
	comInsert2 := parseUintSafe(status2["Com_insert"])
	comUpdate2 := parseUintSafe(status2["Com_update"])
	comDelete2 := parseUintSafe(status2["Com_delete"])
	comCommit2 := parseUintSafe(status2["Com_commit"])

	runStats.ComSelect = comSelect2 - runStats.ComSelect
	runStats.ComInsert = comInsert2 - runStats.ComInsert
	runStats.ComUpdate = comUpdate2 - runStats.ComUpdate
	runStats.ComDelete = comDelete2 - runStats.ComDelete
	runStats.ComCommit = comCommit2 - runStats.ComCommit

	comRollback2 := parseUintSafe(status2["Com_rollback"])
	runStats.ComRollback = comRollback2 - runStats.ComRollback
	runStats.TPS = float64(runStats.ComCommit+runStats.ComRollback) / elapsed

	runStats.Questions = questions2
	runStats.BytesReceived = parseUintSafe(status2["Bytes_received"])
	runStats.BytesSent = parseUintSafe(status2["Bytes_sent"])
	runStats.ThreadsCached = parseUintSafe(status2["Threads_cached"])
	runStats.ThreadsConnected = parseUintSafe(status2["Threads_connected"])
	runStats.ThreadsRunning = parseUintSafe(status2["Threads_running"])
	runStats.AbortedConnects = parseUintSafe(status2["Aborted_connects"])
	runStats.AbortedClients = parseUintSafe(status2["Aborted_clients"])

	info.RunStats = runStats

	return nil
}
