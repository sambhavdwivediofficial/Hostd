package team

const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleMember = "member"
)

var permissionRank = map[string]int{
	RoleMember: 1,
	RoleAdmin:  2,
	RoleOwner:  3,
}

func HasAtLeast(role, required string) bool {
	return permissionRank[role] >= permissionRank[required]
}
