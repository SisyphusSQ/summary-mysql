package formatter

import (
	"errors"
	"fmt"

	"github.com/SisyphusSQ/summary-mysql/internal/collector"
)

var ErrInvalidFormat = errors.New("invalid format")

// Formatter 输出格式化器接口
type Formatter interface {
	Format(info *collector.MySQLInfo) (string, error)
	Name() string
	ContentType() string
}

// NewFormatter 创建格式化器
func NewFormatter(format string) (Formatter, error) {
	switch format {
	case "text":
		return NewTextFormatter(), nil
	case "json":
		return NewJSONFormatter(), nil
	default:
		return nil, fmt.Errorf("%w: %s", ErrInvalidFormat, format)
	}
}
