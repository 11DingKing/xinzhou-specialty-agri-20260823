package security

type Role string

const (
	RoleOperator   Role = "operator"
	RoleTechnician Role = "technician"
)

func (r Role) Valid() bool                 { return r == RoleOperator || r == RoleTechnician }
func (r Role) CanManageInspection() bool  { return r == RoleTechnician }
func (r Role) CanManageReservations() bool { return r == RoleOperator }
