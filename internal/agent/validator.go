package agent

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// MaxDiagnosticInputBytes 与自由试跑自定义 stdin 上限保持一致，
// 确保所有已验证反例都能直接一键带入自定义输入重跑。
const MaxDiagnosticInputBytes = 64 << 10

// InputValidator 校验某道题的一份 ACM 纯文本输入是否合法。
type InputValidator func(input string) error

var problemValidators = map[string]InputValidator{
	"range-sum-queries": validateRangeSumQueries,
}

// HasStrictValidator 返回指定题目是否注册了题型专用 Go 输入校验器。
func HasStrictValidator(slug string) bool {
	_, ok := problemValidators[slug]
	return ok
}

// SupportsProblem 保留兼容查询，等价于 HasStrictValidator。
func SupportsProblem(slug string) bool {
	return HasStrictValidator(slug)
}

// ValidateBaselineInput 对所有支持 WA 诊断（含 AI 自动出题带已审核标程）的题目执行基础输入安全校验。
func ValidateBaselineInput(input string) error {
	if strings.TrimSpace(input) == "" {
		return errors.New("input must not be empty")
	}
	if len(input) > MaxDiagnosticInputBytes {
		return fmt.Errorf("input exceeds %d bytes limit (got %d)", MaxDiagnosticInputBytes, len(input))
	}
	if !utf8.ValidString(input) {
		return errors.New("input must be valid UTF-8")
	}
	if strings.ContainsRune(input, '\x00') {
		return errors.New("input must not contain NUL bytes")
	}
	return nil
}

// ValidateProblemInput 按题目约束校验输入合法性；未注册专用校验器的题目（如 AI 自动出题）走基础安全校验并由标程沙箱二次兜底。
func ValidateProblemInput(slug, input string) error {
	if err := ValidateBaselineInput(input); err != nil {
		return err
	}
	if validator, ok := problemValidators[slug]; ok {
		return validator(input)
	}
	return nil
}

func validateRangeSumQueries(input string) error {
	lines := strings.Split(strings.TrimSuffix(input, "\n"), "\n")
	fields := strings.Fields(lines[0])
	if len(fields) != 2 {
		return errors.New("first line must contain exactly n and q")
	}
	n, err := parseBoundedInt64(fields[0], 1, 200000, "n")
	if err != nil {
		return err
	}
	q, err := parseBoundedInt64(fields[1], 1, 200000, "q")
	if err != nil {
		return err
	}

	if len(lines) != 2+int(q) {
		return fmt.Errorf("expected a header, an array and %d query lines", q)
	}
	values := strings.Fields(lines[1])
	if len(values) != int(n) {
		return fmt.Errorf("second line must contain %d integers", n)
	}
	for i, value := range values {
		if _, err := parseBoundedInt64(value, -1_000_000_000, 1_000_000_000, fmt.Sprintf("a[%d]", i)); err != nil {
			return err
		}
	}

	for i, line := range lines[2:] {
		query := strings.Fields(line)
		if len(query) != 2 {
			return fmt.Errorf("query[%d] must contain exactly l and r", i)
		}
		l, err := parseBoundedInt64(query[0], 0, n-1, fmt.Sprintf("query[%d].l", i))
		if err != nil {
			return err
		}
		r, err := parseBoundedInt64(query[1], 0, n-1, fmt.Sprintf("query[%d].r", i))
		if err != nil {
			return err
		}
		if l > r {
			return fmt.Errorf("query[%d]: l (%d) must be <= r (%d)", i, l, r)
		}
	}
	return nil
}

func parseBoundedInt64(raw string, minVal, maxVal int64, name string) (int64, error) {
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s (%q) is not a valid integer", name, raw)
	}
	// Go 标程的 fmt.Fscan 会把带前导零的整数按八进制读取。
	digits := strings.TrimLeft(raw, "+-")
	if len(digits) > 1 && digits[0] == '0' {
		return 0, fmt.Errorf("%s must not contain leading zeros", name)
	}
	if v < minVal || v > maxVal {
		return 0, fmt.Errorf("%s (%d) out of range [%d, %d]", name, v, minVal, maxVal)
	}
	return v, nil
}
