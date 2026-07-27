package setting

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"code.gitea.io/gitea/modules/log"
	"gopkg.in/ini.v1"
)

type Database struct {
	Type             string
	Host             string
	Name             string
	User             string
	Passwd           string
	Schema           string
	SSLMode          string
	Path             string
	LogSQL           bool
	Charset          string
	UseSQLite3       bool
	UseMySQL         bool
	UseMSSQL         bool
	UsePostgreSQL    bool
	DBConnectRetries int
	DBConnectBackoff time.Duration
	MaxOpenConns     int
	MaxIdleConns     int
	ConnMaxLifetime  time.Duration
	ConnMaxIdleTime  time.Duration
	IterateBufferSize int
}

var (
	DatabaseSetting Database
)

func loadDatabaseFrom(sec *ini.Section) {
	DatabaseSetting.Type = sec.Key("DB_TYPE").MustString("sqlite3")
	DatabaseSetting.Host = sec.Key("HOST").MustString("localhost:3306")
	DatabaseSetting.Name = sec.Key("NAME").MustString("gitea")
	DatabaseSetting.User = sec.Key("USER").MustString("root")
	DatabaseSetting.Passwd = sec.Key("PASSWD").MustString("")
	DatabaseSetting.Schema = sec.Key("SCHEMA").MustString("")
	DatabaseSetting.SSLMode = sec.Key("SSL_MODE").MustString("disable")
	DatabaseSetting.Path = sec.Key("PATH").MustString(filepath.Join(AppDataPath, "gitea.db"))
	DatabaseSetting.LogSQL = sec.Key("LOG_SQL").MustBool(true)
	DatabaseSetting.Charset = sec.Key("CHARSET").MustString("utf8mb4")
	DatabaseSetting.DBConnectRetries = sec.Key("DB_CONNECT_RETRIES").MustInt(10)
	DatabaseSetting.DBConnectBackoff = sec.Key("DB_CONNECT_BACKOFF").MustDuration(3 * time.Second)
	DatabaseSetting.MaxOpenConns = sec.Key("MAX_OPEN_CONNS").MustInt(100)
	DatabaseSetting.MaxIdleConns = sec.Key("MAX_IDLE_CONNS").MustInt(100)
	DatabaseSetting.ConnMaxLifetime = sec.Key("CONN_MAX_LIFE_TIME").MustDuration(0)
	DatabaseSetting.ConnMaxIdleTime = sec.Key("CONN_MAX_IDLE_TIME").MustDuration(0)
	DatabaseSetting.IterateBufferSize = sec.Key("ITERATE_BUFFER_SIZE").MustInt(50)
}

func (db *Database) ConnStr() (string, error) {
	var connStr string
	switch db.Type {
	case "postgres":
		host, port := db.ParsePostgreSQLHostPort()
		if host[0] == '/' {
			connStr = fmt.Sprintf("postgres://%s:%s@/%s?sslmode=%s&host=%s", db.User, db.Passwd, db.Name, db.SSLMode, host)
		} else {
			connStr = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", db.User, db.Passwd, host, port, db.Name, db.SSLMode)
		}
		if !strings.Contains(connStr, "connect_timeout=") {
			connStr += "&connect_timeout=10"
		}
		if !strings.Contains(connStr, "keepalives=") {
			connStr += "&keepalives=1"
		}
		if !strings.Contains(connStr, "keepalives_idle=") {
			connStr += "&keepalives_idle=60"
		}
		if !strings.Contains(connStr, "keepalives_interval=") {
			connStr += "&keepalives_interval=10"
		}
		if !strings.Contains(connStr, "keepalives_count=") {
			connStr += "&keepalives_count=3"
		}
	default:
		return "", errors.New("unknown database type")
	}
	return connStr, nil
}

func (db *Database) ParsePostgreSQLHostPort() (string, string) {
	host, port := "127.0.0.1", "5432"
	if len(db.Host) > 0 {
		if db.Host[0] == '/' {
			host = db.Host
			port = ""
		} else if strings.HasPrefix(db.Host, "address=") {
			// handle address format
		} else {
			parts := strings.Split(db.Host, ":")
			host = parts[0]
			if len(parts) > 1 {
				port = parts[1]
			}
		}
	}
	return host, port
}
