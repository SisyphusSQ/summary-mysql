package collector

import (
	"fmt"
	"time"
)

// MySQLInfo MySQL 采集信息汇总
type MySQLInfo struct {
	Timestamp time.Time `json:"timestamp"`
	Timezone  string    `json:"timezone"`

	// Basic Info
	Version     string `json:"version"`
	VersionComp string `json:"version_compile_os"`
	HostInfo    string `json:"host_info"`

	// Run Stats (from second snapshot for QPS/TPS calculation)
	RunStats *RunStats `json:"run_stats,omitempty"`

	// Variables
	Variables map[string]string `json:"variables,omitempty"`

	// Status
	Status map[string]string `json:"status,omitempty"`

	// Databases
	Databases []string `json:"databases,omitempty"`

	// Plugins
	Plugins []*PluginInfo `json:"plugins,omitempty"`

	// Engines
	Engines []*EngineInfo `json:"engines,omitempty"`

	// Process List
	ProcessList        []*ProcessInfo      `json:"process_list,omitempty"`
	ProcesslistSummary *ProcesslistSummary `json:"processlist_summary,omitempty"`

	// User Stats
	UserStats []*UserStat `json:"user_stats,omitempty"`

	// Replication
	Replication *ReplicationInfo `json:"replication,omitempty"`

	// Binlog
	Binlog *BinlogInfo `json:"binlog,omitempty"`

	// InnoDB Status
	InnoDB *InnoDBInfo `json:"innodb,omitempty"`

	// NDB Status
	NDB *NDBInfo `json:"ndb,omitempty"`

	// Connections
	ConnectionStats *ConnectionStats `json:"connection_stats,omitempty"`

	// Query Cache (deprecated in 8.0)
	QueryCache *QueryCacheInfo `json:"query_cache,omitempty"`

	// Table Cache
	TableCache *TableCacheInfo `json:"table_cache,omitempty"`

	// MyISAM
	MyISAM *MyISAMInfo `json:"myisam,omitempty"`

	// Security
	Security *SecurityInfo `json:"security,omitempty"`

	// Schema Stats
	SchemaStats       []SchemaStats      `json:"schema_stats,omitempty"`
	EngineTableCounts []EngineTableCount `json:"engine_table_counts,omitempty"`
	IndexTypeCounts   []IndexTypeCount   `json:"index_type_counts,omitempty"`
	ColumnTypeCounts  []ColumnTypeCount  `json:"column_type_counts,omitempty"`

	// Noteworthy Technologies
	NoteworthyTech *NoteworthyTech `json:"noteworthy_tech,omitempty"`

	// Status Counters (per day, per second, last 10 secs)
	StatusCounters *StatusCounters `json:"status_counters,omitempty"`

	// Config File
	ConfigFile *ConfigFileInfo `json:"config_file,omitempty"`
}

// RunStats 运行统计 (从两次快照计算)
type RunStats struct {
	Uptime           uint64 `json:"uptime"`
	UptimeSinceFlush uint64 `json:"uptime_since_flush_status"`

	// QPS/TPS (calculated from delta)
	QPS float64 `json:"qps"`
	TPS float64 `json:"tps"`

	// Delta counters (between snapshots)
	Questions   uint64 `json:"questions_delta"`
	ComSelect   uint64 `json:"com_select_delta"`
	ComInsert   uint64 `json:"com_insert_delta"`
	ComUpdate   uint64 `json:"com_update_delta"`
	ComDelete   uint64 `json:"com_delete_delta"`
	ComCommit   uint64 `json:"com_commit_delta"`
	ComRollback uint64 `json:"com_rollback_delta"`

	// Bytes
	BytesReceived uint64 `json:"bytes_received_delta"`
	BytesSent     uint64 `json:"bytes_sent_delta"`

	// Handler
	HandlerReadFirst   uint64 `json:"handler_read_first_delta"`
	HandlerReadKey     uint64 `json:"handler_read_key_delta"`
	HandlerReadNext    uint64 `json:"handler_read_next_delta"`
	HandlerReadPrev    uint64 `json:"handler_read_prev_delta"`
	HandlerReadRnd     uint64 `json:"handler_read_rnd_delta"`
	HandlerReadRndNext uint64 `json:"handler_read_rnd_next_delta"`

	// Table locks
	TableLocksImmediate uint64 `json:"table_locks_immediate_delta"`
	TableLocksWaited    uint64 `json:"table_locks_waited_delta"`

	// Slow queries
	SlowQueries uint64 `json:"slow_queries"`

	// Threads
	ThreadsCached    uint64 `json:"threads_cached"`
	ThreadsConnected uint64 `json:"threads_connected"`
	ThreadsCreated   uint64 `json:"threads_created"`
	ThreadsRunning   uint64 `json:"threads_running"`

	// Max used connections
	MaxUsedConnections     uint64    `json:"max_used_connections"`
	MaxUsedConnectionsTime time.Time `json:"max_used_connections_time"`

	// Aborted
	AbortedConnects uint64 `json:"aborted_connects"`
	AbortedClients  uint64 `json:"aborted_clients"`
}

// PluginInfo 插件信息
type PluginInfo struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Status      string `json:"status"`
	Type        string `json:"type"`
	Library     string `json:"library"`
	License     string `json:"license"`
	LoadVersion uint64 `json:"load_version"`
}

// EngineInfo 存储引擎信息
type EngineInfo struct {
	Name         string `json:"name"`
	Status       string `json:"status"`
	Support      string `json:"support"`
	Comment      string `json:"comment"`
	Transactions bool   `json:"transactions"`
	XA           bool   `json:"xa"`
	Savepoints   bool   `json:"savepoints"`
}

// ProcessInfo 进程信息
type ProcessInfo struct {
	ID       uint32  `json:"id"`
	User     string  `json:"user"`
	Host     string  `json:"host"`
	DB       string  `json:"db"`
	Command  string  `json:"command"`
	Time     int     `json:"time"`
	State    string  `json:"state"`
	Info     string  `json:"info"`
	Progress float64 `json:"progress,omitempty"`
}

// UserStat 用户统计
type UserStat struct {
	User                 string    `json:"user"`
	Host                 string    `json:"host"`
	Plugin               string    `json:"plugin"`
	AuthType             string    `json:"auth_type"`
	SelectPriv           bool      `json:"select_priv"`
	InsertPriv           bool      `json:"insert_priv"`
	UpdatePriv           bool      `json:"update_priv"`
	DeletePriv           bool      `json:"delete_priv"`
	CreatePriv           bool      `json:"create_priv"`
	DropPriv             bool      `json:"drop_priv"`
	ReloadPriv           bool      `json:"reload_priv"`
	ShutdownPriv         bool      `json:"shutdown_priv"`
	ProcessPriv          bool      `json:"process_priv"`
	FilePriv             bool      `json:"file_priv"`
	GrantPriv            bool      `json:"grant_priv"`
	ReferencesPriv       bool      `json:"references_priv"`
	IndexPriv            bool      `json:"index_priv"`
	AlterPriv            bool      `json:"alter_priv"`
	ShowDbPriv           bool      `json:"show_db_priv"`
	SuperPriv            bool      `json:"super_priv"`
	CreateTmpTablePriv   bool      `json:"create_tmp_table_priv"`
	LockTablesPriv       bool      `json:"lock_tables_priv"`
	ExecutePriv          bool      `json:"execute_priv"`
	ReplSlavePriv        bool      `json:"repl_slave_priv"`
	ReplClientPriv       bool      `json:"repl_client_priv"`
	CreateViewPriv       bool      `json:"create_view_priv"`
	ShowViewPriv         bool      `json:"show_view_priv"`
	CreateRoutinePriv    bool      `json:"create_routine_priv"`
	AlterRoutinePriv     bool      `json:"alter_routine_priv"`
	CreateUserPriv       bool      `json:"create_user_priv"`
	EventPriv            bool      `json:"event_priv"`
	TriggerPriv          bool      `json:"trigger_priv"`
	CreateTablespacePriv bool      `json:"create_tablespace_priv"`
	SSLType              string    `json:"ssl_type"`
	SSLCipher            string    `json:"ssl_cipher"`
	X509Issuer           string    `json:"x509_issuer"`
	X509Subject          string    `json:"x509_subject"`
	MaxQuestions         uint64    `json:"max_questions"`
	MaxUpdates           uint64    `json:"max_updates"`
	MaxConnections       uint64    `json:"max_connections"`
	MaxUserConnections   uint64    `json:"max_user_connections"`
	Password             string    `json:"-"`
	PasswordExpired      bool      `json:"password_expired"`
	PasswordLastChanged  time.Time `json:"password_last_changed"`
	PasswordLifetime     *uint16   `json:"password_lifetime"`
	AccountLocked        bool      `json:"account_locked"`
	AccountLockedTime    time.Time `json:"account_locked_time"`
	CreateLoginPriv      bool      `json:"create_login_priv"`
}

// ReplicationInfo 主从复制信息
type ReplicationInfo struct {
	IsMaster           bool   `json:"is_master"`
	IsSlave            bool   `json:"is_slave"`
	MasterHost         string `json:"master_host"`
	MasterUser         string `json:"master_user"`
	MasterPort         uint32 `json:"master_port"`
	MasterLogFile      string `json:"master_log_file"`
	ReadMasterLogPos   uint64 `json:"read_master_log_pos"`
	RelayLogFile       string `json:"relay_log_file"`
	RelayLogPos        uint64 `json:"relay_log_pos"`
	RelayMasterLogFile string `json:"relay_master_log_file"`
	ExecMasterLogPos   uint64 `json:"exec_master_log_pos"`
	SlaveIORunning     bool   `json:"slave_io_running"`
	SlaveSQLRunning    bool   `json:"slave_sql_running"`
	ReplicateDoDB      string `json:"replicate_do_db"`
	ReplicateIgnoreDB  string `json:"replicate_ignore_db"`
	LastIOError        string `json:"last_io_error"`
	LastSQLError       string `json:"last_sql_error"`
	SkipCounter        uint64 `json:"skip_counter"`

	// GTID
	GTIDExecuted string `json:"gtid_executed"`
	GTIDOwned    string `json:"gtid_owned"`
	GTIDMode     string `json:"gtid_mode"`

	// Seconds behind master
	SecondsBehindMaster *int32 `json:"seconds_behind_master"`

	// Master info
	MasterUUID     string `json:"master_uuid"`
	MasterInfoFile string `json:"master_info_file"`
	SQLDelay       int32  `json:"sql_delay"`
	SQLRunning     bool   `json:"sql_running"`
	UntilCondition string `json:"until_condition"`
	UntilLogFile   string `json:"until_log_file"`
	UntilLogPos    uint64 `json:"until_log_pos"`

	// Channel
	ChannelName string `json:"channel_name"`
}

// BinlogInfo Binlog 信息
type BinlogInfo struct {
	LogBasename         string `json:"log_basename"`
	LogPos              uint64 `json:"log_pos"`
	BinlogDoDB          string `json:"binlog_do_db"`
	BinlogIgnoreDB      string `json:"binlog_ignore_db"`
	MaxBinlogSize       uint64 `json:"max_binlog_size"`
	BinlogCacheSize     uint64 `json:"binlog_cache_size"`
	BinlogStmtCacheSize uint64 `json:"binlog_stmt_cache_size"`
	BinlogFormat        string `json:"binlog_format"`
	BinlogRowImage      string `json:"binlog_row_image"`
	SyncBinlog          int32  `json:"sync_binlog"`

	// Binary logs
	BinlogFiles []BinlogFile `json:"binlog_files"`

	// GTID
	GTIDExecuted string `json:"gtid_executed"`
	GTIDPurged   string `json:"gtid_purged"`
}

// BinlogFile Binlog 文件信息
type BinlogFile struct {
	FileName string `json:"file_name"`
	FileSize uint64 `json:"file_size"`
}

// InnoDBInfo InnoDB 状态信息
type InnoDBInfo struct {
	BufferPool *InnoDBBufferPool `json:"buffer_pool,omitempty"`
	Metrics    *InnoDBMetrics    `json:"metrics,omitempty"`
	Status     string            `json:"status,omitempty"`
}

// InnoDBBufferPool InnoDB 缓冲池信息
type InnoDBBufferPool struct {
	TotalSize    uint64  `json:"total_size"`
	InstanceSize uint64  `json:"instance_size"`
	Instances    uint32  `json:"instances"`
	UsagePercent float64 `json:"usage_percent"`
	PagesTotal   uint64  `json:"pages_total"`
	PagesData    uint64  `json:"pages_data"`
	PagesDirty   uint64  `json:"pages_dirty"`
	PagesFlushed uint64  `json:"pages_flushed"`
	PagesFree    uint64  `json:"pages_free"`
	ReadHits     float64 `json:"read_hits"`
}

// InnoDBMetrics InnoDB 指标
type InnoDBMetrics struct {
	Transactions       uint64 `json:"transactions"`
	TransactionsActive uint64 `json:"transactions_active"`
	LockWaits          uint64 `json:"lock_waits"`
	LockTime           uint64 `json:"lock_time"`
	RowLockTime        uint64 `json:"row_lock_time"`
	RowLockTimeAvg     uint64 `json:"row_lock_time_avg"`
	RowsInserted       uint64 `json:"rows_inserted"`
	RowsUpdated        uint64 `json:"rows_updated"`
	RowsDeleted        uint64 `json:"rows_deleted"`
	RowsRead           uint64 `json:"rows_read"`
	OSFileReads        uint64 `json:"os_file_reads"`
	OSFileWrites       uint64 `json:"os_file_writes"`
	OSFileSyncs        uint64 `json:"os_file_syncs"`
	PurgeDone          uint64 `json:"purge_done"`
	PurgeUndo          uint64 `json:"purge_undo"`
}

// NDBInfo NDB Cluster 状态信息
type NDBInfo struct {
	Connected                     bool            `json:"connected"`
	ClusterConnections            uint32          `json:"cluster_connections"`
	NumberOfDataNodes             uint32          `json:"number_of_data_nodes"`
	NumberOfOrderedIndexFragments uint32          `json:"number_of_ordered_index_fragments"`
	NumberOfFragments             uint32          `json:"number_of_fragments"`
	NumberOfLostFragments         uint32          `json:"number_of_lost_fragments"`
	NodeStatus                    []NDBNodeStatus `json:"node_status"`
}

// NDBNodeStatus NDB 节点状态
type NDBNodeStatus struct {
	NodeID     uint32 `json:"node_id"`
	NodeStatus string `json:"node_status"`
	NodeType   string `json:"node_type"`
	StartPhase int32  `json:"start_phase"`
	BuildID    uint32 `json:"build_id"`
}

// ConnectionStats 连接统计
type ConnectionStats struct {
	MaxUsedConnections     uint64            `json:"max_used_connections"`
	MaxUsedConnectionsTime time.Time         `json:"max_used_connections_time"`
	AbortedConnects        uint64            `json:"aborted_connects"`
	AbortedClients         uint64            `json:"aborted_clients"`
	ThreadsCached          uint64            `json:"threads_cached"`
	ThreadsConnected       uint64            `json:"threads_connected"`
	ThreadsCreated         uint64            `json:"threads_created"`
	ThreadsRunning         uint64            `json:"threads_running"`
	ConnectionErrors       map[string]uint64 `json:"connection_errors"`
}

// QueryCacheInfo 查询缓存信息 (MySQL 5.7 及之前)
type QueryCacheInfo struct {
	QueryCacheType        uint32  `json:"query_cache_type"`
	QueryCacheSize        uint64  `json:"query_cache_size"`
	QueryCacheLimit       uint64  `json:"query_cache_limit"`
	QueryCacheMinResUnit  uint64  `json:"query_cache_min_res_unit"`
	QueryCacheTotalBlocks uint64  `json:"query_cache_total_blocks"`
	QueryCacheFreeBlocks  uint64  `json:"query_cache_free_blocks"`
	QueryCacheUsedBlocks  uint64  `json:"query_cache_used_blocks"`
	QueryCacheHits        uint64  `json:"query_cache_hits"`
	QueryCacheInserts     uint64  `json:"query_cache_inserts"`
	QueryCacheNotCached   uint64  `json:"query_cache_not_cached"`
	QueryCachePrunes      uint64  `json:"query_cache_prunes"`
	HitToInsertRatio      float64 `json:"hit_to_insert_ratio"`
}

// TableCacheInfo 表缓存信息
type TableCacheInfo struct {
	Size  uint64  `json:"size"`  // table_cache size
	Usage float64 `json:"usage"` // percentage used
}

// MyISAMInfo MyISAM 存储引擎信息
type MyISAMInfo struct {
	KeyCacheSize uint64  `json:"key_cache_size"`
	PctUsed      float64 `json:"pct_used"`      // percentage used
	UnflushedPct float64 `json:"unflushed_pct"` // percentage unflushed
}

// SecurityInfo 安全信息
type SecurityInfo struct {
	TotalUsers          int  `json:"total_users"`
	AnonymousUsers      int  `json:"anonymous_users"`
	UsersWithoutPw      int  `json:"users_without_pw"`
	OldPasswordUsers    int  `json:"old_password_users"`
	OldPasswordsEnabled bool `json:"old_passwords_enabled"`
}

// SchemaStats 数据库对象统计
type SchemaStats struct {
	Database string `json:"database"`
	Tables   int    `json:"tables"`
	Views    int    `json:"views"`
	SPs      int    `json:"stored_procedures"`
	Trigs    int    `json:"triggers"`
	Funcs    int    `json:"functions"`
	FKs      int    `json:"foreign_keys"`
	Partn    int    `json:"partitions"`
}

// EngineTableCount 按存储引擎统计表数量
type EngineTableCount struct {
	Engine string `json:"engine"`
	Count  int    `json:"count"`
}

// IndexTypeCount 按索引类型统计
type IndexTypeCount struct {
	IndexType string `json:"index_type"` // BTREE, HASH, FULLTEXT, RTREE
	Count     int    `json:"count"`
}

// ColumnTypeCount 按列类型统计
type ColumnTypeCount struct {
	ColumnType string `json:"column_type"` // char, varchar, int, text, etc.
	Count      int    `json:"count"`
}

// NoteworthyTech 关键技术检测
type NoteworthyTech struct {
	FullTextIndexing       bool `json:"full_text_indexing"`
	GeospatialTypes        bool `json:"geospatial_types"`
	ForeignKeys            bool `json:"foreign_keys"`
	Partitioning           bool `json:"partitioning"`
	InnoDBCompression      bool `json:"innodb_compression"`
	SSL                    bool `json:"ssl"`
	ExplicitLockTables     bool `json:"explicit_lock_tables"`
	DelayedInsert          bool `json:"delayed_insert"`
	XATransactions         bool `json:"xa_transactions"`
	NDBCluster             bool `json:"ndb_cluster"`
	PreparedStatements     bool `json:"prepared_statements"`
	PreparedStatementCount int  `json:"prepared_statement_count"`
}

// ProcesslistSummary 进程列表汇总
type ProcesslistSummary struct {
	ByCommand ProcesslistByGroup `json:"by_command"`
	ByUser    ProcesslistByGroup `json:"by_user"`
	ByHost    ProcesslistByGroup `json:"by_host"`
	ByDB      ProcesslistByGroup `json:"by_db"`
	ByState   ProcesslistByGroup `json:"by_state"`
}

// ProcesslistByGroup 按组统计进程列表
type ProcesslistByGroup struct {
	Groups []ProcesslistGroup `json:"groups"`
}

// ProcesslistGroup 进程组
type ProcesslistGroup struct {
	Key     string `json:"key"`      // Group key (command, user, host, etc.)
	Count   int    `json:"count"`    // Total count
	Working int    `json:"working"`  // Count not in Sleep
	SumTime int    `json:"sum_time"` // Sum of Time column
	MaxTime int    `json:"max_time"` // Max of Time column
}

// StatusCounters 状态计数器 (来自两次快照)
type StatusCounters struct {
	Variables []StatusCounter `json:"variables"`
}

// StatusCounter 单个状态计数器
type StatusCounter struct {
	Name       string  `json:"name"`
	PerDay     float64 `json:"per_day"`
	PerSecond  float64 `json:"per_second"`
	Last10Secs float64 `json:"last_10_secs"`
}

// ConfigFileInfo 配置文件信息
type ConfigFileInfo struct {
	FilePath     string            `json:"file_path"`
	HasMySQL     bool              `json:"has_mysql"`
	MySQLConfig  map[string]string `json:"mysql_config"`
	ClientConfig map[string]string `json:"client_config"`
}

// Config 采集配置
type Config struct {
	CollectVariables   bool   `mapstructure:"variables"`
	CollectStatus      bool   `mapstructure:"status"`
	CollectDatabases   bool   `mapstructure:"databases"`
	CollectPlugins     bool   `mapstructure:"plugins"`
	CollectEngines     bool   `mapstructure:"engines"`
	CollectProcessList bool   `mapstructure:"process_list"`
	CollectUsers       bool   `mapstructure:"users"`
	CollectReplication bool   `mapstructure:"replication"`
	CollectBinlog      bool   `mapstructure:"binlog"`
	CollectInnoDB      bool   `mapstructure:"innodb"`
	CollectNDB         bool   `mapstructure:"ndb"`
	Snapshot           bool   `mapstructure:"snapshot"`
	CollectSchema      bool   `mapstructure:"schema"`
	CollectSecurity    bool   `mapstructure:"security"`
	CollectTableCache  bool   `mapstructure:"table_cache"`
	CollectMyISAM      bool   `mapstructure:"myisam"`
	CollectConfigFile  bool   `mapstructure:"config_file"`
	AllDatabases       bool   `mapstructure:"all_databases"`
	Databases          string `mapstructure:"databases_filter"`
}

// DefaultConfig 默认采集配置
func DefaultConfig() *Config {
	return &Config{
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
	}
}

// DBConfig 数据库连接配置
type DBConfig struct {
	Host     string `json:"host" mapstructure:"host"`
	Port     int    `json:"port" mapstructure:"port"`
	User     string `json:"user" mapstructure:"user"`
	Password string `json:"password" mapstructure:"password"`
	Database string `json:"database" mapstructure:"database"`

	// Connection options
	MaxOpenConns    int           `json:"max_open_conns" mapstructure:"max_open_conns"`
	MaxIdleConns    int           `json:"max_idle_conns" mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `json:"conn_max_lifetime" mapstructure:"conn_max_lifetime"`

	// Timeout
	Timeout time.Duration `json:"timeout" mapstructure:"timeout"`
}

// DSN returns the MySQL DSN string
func (c *DBConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?timeout=%s&parseTime=true",
		c.User,
		c.Password,
		c.Host,
		c.Port,
		c.Database,
		c.Timeout.String(),
	)
}
