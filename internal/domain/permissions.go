package domain

type Permission string

const (
	PermissionRead    Permission = "read"
	PermissionWrite   Permission = "write"
	PermissionOperate Permission = "operate"
	PermissionAdmin   Permission = "admin"
)

func RolePermissions(role string) []Permission {
	switch role {
	case "operator":
		return []Permission{PermissionRead, PermissionWrite, PermissionOperate}
	case "technician":
		return []Permission{PermissionRead, PermissionOperate}
	default:
		return nil
	}
}
func HasPermission(role string, permission Permission) bool {
	for _, item := range RolePermissions(role) {
		if item == permission {
			return true
		}
	}
	return false
}
