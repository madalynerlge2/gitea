package db

import (
	"context"
	"fmt"
	"strings"
	"time"

	"code.gitea.io/gitea/modules/setting"
	"xorm.io/xorm"
)

var x *xorm.Engine

func InitEngineWithParams(ctx context.Context, opts *setting.Database) error {
	connStr, err := opts.ConnStr()
	if err != nil {
		return err
	}
	x, err = xorm.NewEngine(opts.Type, connStr)
	if err != nil {
		return err
	}
	x.SetMaxOpenConns(opts.MaxOpenConns)
	x.SetMaxIdleConns(opts.MaxIdleConns)
	x.SetConnMaxLifetime(opts.ConnMaxLifetime)
	if opts.ConnMaxIdleTime > 0 {
		x.SetConnMaxIdleTime(opts.ConnMaxIdleTime)
	}
	return nil
}
