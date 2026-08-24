package reporting

func LabelStatus(status string) string {
	switch status {
	case "active":
		return "运行中"
	case "quarantined":
		return "隔离"
	case "retired":
		return "退役"
	case "open":
		return "待处理"
	case "acknowledged":
		return "已确认"
	default:
		return status
	}
}
func LabelSeverity(severity string) string {
	switch severity {
	case "critical":
		return "严重"
	case "warning":
		return "警告"
	case "info":
		return "提示"
	default:
		return severity
	}
}
