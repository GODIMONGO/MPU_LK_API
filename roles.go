package mpulk

import "context"

// Role — роль пользователя в приложении ЛК.
type Role struct {
	Name string `json:"Name"`
}

// RoleInfo — данные о ролях из /lk/role/me.
type RoleInfo struct {
	ID   string `json:"Id"`
	Apps struct {
		LK struct {
			Roles []Role `json:"Roles"`
		} `json:"Lk"`
	} `json:"Apps"`
}

type roleResponse struct {
	Data RoleInfo `json:"data"`
}

// GetMyRoles возвращает роли текущего пользователя (api.mospolytech.ru/lk/role/me).
// Требует валидного JWT (см. Login/RefreshToken).
func (c *Client) GetMyRoles(ctx context.Context) (*RoleInfo, error) {
	var out roleResponse
	if err := c.APIGetJSON(ctx, ServiceLK, "/role/me", &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// RoleNames возвращает плоский список имён ролей пользователя в ЛК.
func (r *RoleInfo) RoleNames() []string {
	if r == nil {
		return nil
	}
	names := make([]string, 0, len(r.Apps.LK.Roles))
	for _, role := range r.Apps.LK.Roles {
		names = append(names, role.Name)
	}
	return names
}
