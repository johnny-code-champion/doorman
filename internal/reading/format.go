package reading

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Format renders one reading using the supported {{.Field}} tokens.
func (r Reading) Format(format string, historyMinutes int) (string, error) {
	var b strings.Builder
	for {
		i := strings.Index(format, "{{.")
		if i < 0 {
			b.WriteString(format)
			break
		}
		b.WriteString(format[:i])
		rest := format[i+3:]
		j := strings.Index(rest, "}}")
		if j < 0 {
			return "", fmt.Errorf("format: missing }}")
		}
		name := rest[:j]
		switch name {
		case "Status":
			if r.Occupancy {
				b.WriteString("in")
			} else {
				b.WriteString("out")
			}
		case "People":
			b.WriteString(strconv.Itoa(r.People))
		case "Noise":
			b.WriteString(strconv.Itoa(r.NoiseLevel))
		case "LastActivity":
			b.WriteString(r.LastActivity)
		case "Updated":
			b.WriteString(localTime(r.Updated))
		case "Timestamp":
			b.WriteString(r.Updated)
		case "Window":
			b.WriteString(windowLabel(historyMinutes))
		case "History":
			b.WriteString(bars(r.History, historyMinutes))
		default:
			return "", fmt.Errorf("format: unknown field {{.%s}}", name)
		}
		format = rest[j+2:]
	}
	return b.String(), nil
}

func localTime(s string) string {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.Local().Format("15:04")
	}
	return s
}
