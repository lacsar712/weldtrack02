package track

import (
	"errors"
	"fmt"
	"strings"
)

var ErrRetryable = errors.New("weldtrack retryable")

func WrapRetryable(op string, err error) error {
	if err == nil {
		return nil
	}
	if strings.TrimSpace(op) == "" {
		op = "op"
	}
	return fmt.Errorf("%s: %w", op, ErrRetryable)
}

func IsRetryable(err error) bool {
	// 沿包装链识别 retry：WrapRetryable 经 fmt.Errorf("%w") 产出的是新
	// wrapError，上层 FanoutMark 又会再包一层 %w。err == ErrRetryable 只比
	// 最外层指针与哨兵指针，包装后恒不等，补焊链被误判 terminal。
	// errors.Is 递归 Unwrap，即使 ErrRetryable 被埋在多层 %w 下也能命中。
	return errors.Is(err, ErrRetryable)
}

func ClassifyOutcome(err error) string {
	if err == nil {
		return "ok"
	}
	if IsRetryable(err) {
		return "retry"
	}
	return "terminal"
}
