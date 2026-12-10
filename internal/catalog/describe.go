package catalog

import "fmt"

func Describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int %d", x)
	case string:
		return fmt.Sprintf("string %q", x)
	case fmt.Stringer:
		return "Stringer " + fmt.Sprint(x)
	default:
		return fmt.Sprintf("kiểu khác %T", x)
	}
}
