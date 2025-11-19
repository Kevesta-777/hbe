package repository

const(
	UserPermissionAllowUseEnett int = 1
)

func(m *PermissionObject) CheckPermission(permissionId int) bool {

	for _, v := range m.Permissions {
		if v == permissionId {
			return true
		}
	}

	return false
}

func(m *User) CheckPermission(permissionId int) bool {

	if m.PermissionObject != nil {
		return m.PermissionObject.CheckPermission(permissionId)
	}

	return false
}